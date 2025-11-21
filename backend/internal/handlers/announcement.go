package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"findomax/backend/internal/config"
	"findomax/backend/internal/database"
	"findomax/backend/internal/models"
	"findomax/backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AnnouncementHandler struct {
	cfg           *config.Config
	searchService *services.SearchService
	emailService  *services.EmailService
}

func NewAnnouncementHandler(cfg *config.Config, searchService *services.SearchService, emailService *services.EmailService) *AnnouncementHandler {
	return &AnnouncementHandler{
		cfg:           cfg,
		searchService: searchService,
		emailService:  emailService,
	}
}

// CreateAnnouncementRequest represents announcement creation payload
type CreateAnnouncementRequest struct {
	Type          models.AnnouncementType `json:"type" binding:"required,oneof=lost found"`
	Title         string                  `json:"title" binding:"required"`
	Description   string                  `json:"description"`
	Category      string                  `json:"category" binding:"required"`
	Country       string                  `json:"country" binding:"required"`
	City          string                  `json:"city" binding:"required"`
	Neighborhood  string                  `json:"neighborhood"`
	Address       string                  `json:"address"`
	Latitude      *float64                `json:"latitude"`
	Longitude     *float64                `json:"longitude"`
	LostFoundDate *time.Time              `json:"lost_found_date"`
	Images        []string                `json:"images"`
	Documents     []string                `json:"documents"`
	ContactPhone  string                  `json:"contact_phone"`
	ContactEmail  string                  `json:"contact_email"`
	GuestEmail    string                  `json:"guest_email"` // For guest posts
}

// CreateAnnouncement creates a new announcement
func (h *AnnouncementHandler) CreateAnnouncement(c *gin.Context) {
	var req CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user is authenticated
	userID, exists := c.Get("user_id")
	isAuthenticated := exists

	// For "lost" items, require authentication
	if req.Type == models.TypeLost && !isAuthenticated {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required to post lost items"})
		return
	}

	// For guest posts (found items), check if feature is enabled
	if !isAuthenticated && !h.cfg.Features.AllowGuestPosts {
		c.JSON(http.StatusForbidden, gin.H{"error": "Guest posts are not allowed"})
		return
	}

	// Create announcement
	announcement := models.Announcement{
		Type:         req.Type,
		Title:        req.Title,
		Description:  req.Description,
		Category:     req.Category,
		Country:      req.Country,
		City:         req.City,
		Neighborhood: req.Neighborhood,
		Address:      req.Address,
		LostFoundDate: req.LostFoundDate,
		Images:       req.Images,
		Documents:    req.Documents,
		ContactPhone: req.ContactPhone,
		ContactEmail: req.ContactEmail,
		Status:       models.StatusActive,
	}

	// Set location if provided
	if req.Latitude != nil && req.Longitude != nil {
		announcement.Location = &models.Point{
			Lat: *req.Latitude,
			Lng: *req.Longitude,
		}
	}

	// Set user or guest info
	if isAuthenticated {
		uid := userID.(uint)
		announcement.UserID = &uid
		announcement.IsGuestPost = false
	} else {
		announcement.IsGuestPost = true
		announcement.GuestEmail = req.GuestEmail
	}

	// Save announcement
	if err := database.DB.Create(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create announcement"})
		return
	}

	// Log activity
	activity := models.Activity{
		Action:         "announcement.created",
		EntityType:     "announcement",
		EntityID:       &announcement.ID,
		AnnouncementID: &announcement.ID,
		Description:    fmt.Sprintf("Announcement '%s' created", announcement.Title),
		IPAddress:      c.ClientIP(),
		UserAgent:      c.GetHeader("User-Agent"),
	}
	if isAuthenticated {
		uid := userID.(uint)
		activity.UserID = &uid
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusCreated, gin.H{
		"message":      "Announcement created successfully",
		"announcement": announcement,
	})
}

// GetAnnouncements handles filtered search of announcements
func (h *AnnouncementHandler) GetAnnouncements(c *gin.Context) {
	// Parse query parameters
	filters := services.SearchFilters{
		Type:         c.Query("type"),
		Category:     c.Query("category"),
		Country:      c.Query("country"),
		City:         c.Query("city"),
		Neighborhood: c.Query("neighborhood"),
		SortBy:       c.DefaultQuery("sort_by", "promoted"),
		SortOrder:    c.DefaultQuery("sort_order", "desc"),
	}

	// Parse boolean filters
	if c.Query("deposited_police") == "true" {
		filters.DepositedPolice = true
	}
	if c.Query("promoted") == "true" {
		filters.Promoted = true
	}

	// Parse geolocation
	if latStr := c.Query("latitude"); latStr != "" {
		if lat, err := strconv.ParseFloat(latStr, 64); err == nil {
			filters.Latitude = &lat
		}
	}
	if lngStr := c.Query("longitude"); lngStr != "" {
		if lng, err := strconv.ParseFloat(lngStr, 64); err == nil {
			filters.Longitude = &lng
		}
	}
	if radiusStr := c.Query("radius_km"); radiusStr != "" {
		if radius, err := strconv.ParseFloat(radiusStr, 64); err == nil {
			filters.RadiusKM = &radius
		}
	}

	// Parse pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	filters.Page = page
	filters.PerPage = perPage

	// Execute search
	result, err := h.searchService.Search(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Search failed"})
		return
	}

	// Mask contact info for public view
	userID, isAuth := c.Get("user_id")
	userRole, _ := c.Get("user_role")
	isAdmin := userRole == models.RoleAdmin
	
	for i := range result.Announcements {
		// Only mask if not owner or admin
		isOwner := false
		if isAuth && result.Announcements[i].UserID != nil {
			isOwner = *result.Announcements[i].UserID == userID.(uint)
		}
		if !isOwner && !isAdmin {
			result.Announcements[i].MaskContactInfo()
		}
	}

	c.JSON(http.StatusOK, result)
}

// GetAnnouncementByID retrieves a single announcement by ID
func (h *AnnouncementHandler) GetAnnouncementByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid announcement ID"})
		return
	}

	var announcement models.Announcement
	err = database.DB.Preload("User").
		Preload("PoliceOffice").
		First(&announcement, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Announcement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check if user can view this announcement
	userID, isAuth := c.Get("user_id")
	userRole, _ := c.Get("user_role")
	isAdmin := userRole == models.RoleAdmin

	var uid *uint
	if isAuth {
		u := userID.(uint)
		uid = &u
	}

	if !announcement.CanBeViewedBy(uid, isAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "You don't have permission to view this announcement"})
		return
	}

	// Mask contact info if not owner or admin
	isOwner := false
	if isAuth && announcement.UserID != nil {
		isOwner = *announcement.UserID == userID.(uint)
	}
	if !isOwner && !isAdmin {
		announcement.MaskContactInfo()
	}

	c.JSON(http.StatusOK, announcement)
}

// UpdateAnnouncementRequest represents announcement update payload
type UpdateAnnouncementRequest struct {
	Title         *string    `json:"title"`
	Description   *string    `json:"description"`
	Category      *string    `json:"category"`
	Neighborhood  *string    `json:"neighborhood"`
	Address       *string    `json:"address"`
	LostFoundDate *time.Time `json:"lost_found_date"`
	Images        *[]string  `json:"images"`
	Documents     *[]string  `json:"documents"`
	ContactPhone  *string    `json:"contact_phone"`
	ContactEmail  *string    `json:"contact_email"`
}

// UpdateAnnouncement updates an existing announcement
func (h *AnnouncementHandler) UpdateAnnouncement(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid announcement ID"})
		return
	}

	userID := c.GetUint("user_id")
	userRole, _ := c.Get("user_role")
	isAdmin := userRole == models.RoleAdmin

	// Find announcement
	var announcement models.Announcement
	if err := database.DB.First(&announcement, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Announcement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check permissions
	isOwner := announcement.UserID != nil && *announcement.UserID == userID
	if !isOwner && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "You don't have permission to update this announcement"})
		return
	}

	// Parse update request
	var req UpdateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	if req.Title != nil {
		announcement.Title = *req.Title
	}
	if req.Description != nil {
		announcement.Description = *req.Description
	}
	if req.Category != nil {
		announcement.Category = *req.Category
	}
	if req.Neighborhood != nil {
		announcement.Neighborhood = *req.Neighborhood
	}
	if req.Address != nil {
		announcement.Address = *req.Address
	}
	if req.LostFoundDate != nil {
		announcement.LostFoundDate = req.LostFoundDate
	}
	if req.Images != nil {
		announcement.Images = *req.Images
	}
	if req.Documents != nil {
		announcement.Documents = *req.Documents
	}
	if req.ContactPhone != nil {
		announcement.ContactPhone = *req.ContactPhone
	}
	if req.ContactEmail != nil {
		announcement.ContactEmail = *req.ContactEmail
	}

	// Save changes
	if err := database.DB.Save(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update announcement"})
		return
	}

	// Log activity
	activity := models.Activity{
		UserID:         &userID,
		Action:         "announcement.updated",
		EntityType:     "announcement",
		EntityID:       &announcement.ID,
		AnnouncementID: &announcement.ID,
		Description:    fmt.Sprintf("Announcement '%s' updated", announcement.Title),
		IPAddress:      c.ClientIP(),
		UserAgent:      c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusOK, gin.H{
		"message":      "Announcement updated successfully",
		"announcement": announcement,
	})
}

// MarkRetrieved marks an announcement as retrieved
func (h *AnnouncementHandler) MarkRetrieved(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid announcement ID"})
		return
	}

	userID := c.GetUint("user_id")
	userRole, _ := c.Get("user_role")
	isAdmin := userRole == models.RoleAdmin

	// Find announcement
	var announcement models.Announcement
	if err := database.DB.First(&announcement, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Announcement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check permissions
	isOwner := announcement.UserID != nil && *announcement.UserID == userID
	if !isOwner && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "You don't have permission to mark this announcement"})
		return
	}

	// Update status
	announcement.Status = models.StatusRetrieved
	if err := database.DB.Save(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update announcement"})
		return
	}

	// Log activity
	activity := models.Activity{
		UserID:         &userID,
		Action:         "announcement.marked_retrieved",
		EntityType:     "announcement",
		EntityID:       &announcement.ID,
		AnnouncementID: &announcement.ID,
		Description:    fmt.Sprintf("Announcement '%s' marked as retrieved", announcement.Title),
		IPAddress:      c.ClientIP(),
		UserAgent:      c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusOK, gin.H{
		"message":      "Announcement marked as retrieved",
		"announcement": announcement,
	})
}

// PromoteAnnouncementRequest represents promotion request payload
type PromoteAnnouncementRequest struct {
	Days int `json:"days" binding:"required,min=1,max=90"`
}

// PromoteAnnouncement promotes an announcement (mock payment)
func (h *AnnouncementHandler) PromoteAnnouncement(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid announcement ID"})
		return
	}

	userID := c.GetUint("user_id")

	// Find announcement
	var announcement models.Announcement
	if err := database.DB.First(&announcement, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Announcement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check permissions
	isOwner := announcement.UserID != nil && *announcement.UserID == userID
	if !isOwner {
		c.JSON(http.StatusForbidden, gin.H{"error": "You don't have permission to promote this announcement"})
		return
	}

	// Parse request
	var req PromoteAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Calculate promotion cost (mock pricing: $1 per day)
	amount := float64(req.Days) * 1.0

	// Create transaction (mock payment - auto-completed)
	announcementID := uint(id)
	transaction := models.Transaction{
		Type:           models.TransactionPromotion,
		Status:         models.TransactionCompleted, // Mock: auto-complete
		Amount:         amount,
		Currency:       "USD",
		UserID:         userID,
		AnnouncementID: &announcementID,
		PaymentMethod:  "mock",
		PaymentID:      fmt.Sprintf("mock_%d_%d", time.Now().Unix(), id),
	}

	if err := database.DB.Create(&transaction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create transaction"})
		return
	}

	// Update announcement promotion
	promotedUntil := time.Now().Add(time.Duration(req.Days) * 24 * time.Hour)
	announcement.Promoted = true
	announcement.PromotedUntil = &promotedUntil

	if err := database.DB.Save(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to promote announcement"})
		return
	}

	// Log activity
	activity := models.Activity{
		UserID:         &userID,
		Action:         "announcement.promoted",
		EntityType:     "announcement",
		EntityID:       &announcement.ID,
		AnnouncementID: &announcement.ID,
		Description:    fmt.Sprintf("Announcement '%s' promoted for %d days", announcement.Title, req.Days),
		IPAddress:      c.ClientIP(),
		UserAgent:      c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusOK, gin.H{
		"message":        "Announcement promoted successfully",
		"announcement":   announcement,
		"transaction":    transaction,
		"promoted_until": promotedUntil,
	})
}

// ContactRequest represents contact form payload
type ContactRequest struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required,email"`
	Message string `json:"message" binding:"required"`
}

// Contact sends a message to announcement owner
func (h *AnnouncementHandler) Contact(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid announcement ID"})
		return
	}

	// Find announcement
	var announcement models.Announcement
	err = database.DB.Preload("User").First(&announcement, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Announcement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Parse request
	var req ContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Determine recipient email
	recipientEmail := ""
	if announcement.UserID != nil && announcement.User != nil {
		recipientEmail = announcement.User.Email
	} else if announcement.GuestEmail != "" {
		recipientEmail = announcement.GuestEmail
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No contact information available"})
		return
	}

	// Send email
	err = h.emailService.SendContactMessage(recipientEmail, req.Name, req.Message, announcement.Title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send message"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Message sent successfully",
	})
}
