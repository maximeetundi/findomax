package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"findomax/backend/internal/database"
	"findomax/backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PoliceHandler struct{}

func NewPoliceHandler() *PoliceHandler {
	return &PoliceHandler{}
}

// AddPoliceNoteRequest represents police note request payload
type AddPoliceNoteRequest struct {
	Note string `json:"note" binding:"required"`
}

// AddPoliceNote adds an official police note to an announcement
func (h *PoliceHandler) AddPoliceNote(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid announcement ID"})
		return
	}

	userID := c.GetUint("user_id")
	userRole, _ := c.Get("user_role")

	// Only verified police and admin can add notes
	if userRole != models.RolePolice && userRole != models.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
		return
	}

	// If police, must be verified
	if userRole == models.RolePolice {
		var user models.User
		if err := database.DB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
			return
		}
		if !user.IsPoliceVerified() {
			c.JSON(http.StatusForbidden, gin.H{"error": "Police account not verified by admin"})
			return
		}
	}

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

	// Parse request
	var req AddPoliceNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Add police note
	announcement.PoliceOfficerNote = req.Note
	if err := database.DB.Save(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add note"})
		return
	}

	// Log activity
	activity := models.Activity{
		UserID:         &userID,
		Action:         "police.note_added",
		EntityType:     "announcement",
		EntityID:       &announcement.ID,
		AnnouncementID: &announcement.ID,
		Description:    fmt.Sprintf("Police note added to '%s'", announcement.Title),
		IPAddress:      c.ClientIP(),
		UserAgent:      c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusOK, gin.H{
		"message":      "Police note added successfully",
		"announcement": announcement,
	})
}

// MarkDepositedRequest represents deposited police request payload
type MarkDepositedRequest struct {
	PoliceOfficeID uint `json:"police_office_id" binding:"required"`
}

// MarkDeposited marks an announcement as deposited at police office
func (h *PoliceHandler) MarkDeposited(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid announcement ID"})
		return
	}

	userID := c.GetUint("user_id")
	userRole, _ := c.Get("user_role")

	// Only verified police and admin can mark as deposited
	if userRole != models.RolePolice && userRole != models.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
		return
	}

	// If police, must be verified
	if userRole == models.RolePolice {
		var user models.User
		if err := database.DB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
			return
		}
		if !user.IsPoliceVerified() {
			c.JSON(http.StatusForbidden, gin.H{"error": "Police account not verified by admin"})
			return
		}
	}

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

	// Parse request
	var req MarkDepositedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify police office exists
	var policeOffice models.PoliceOffice
	if err := database.DB.First(&policeOffice, req.PoliceOfficeID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Police office not found"})
		return
	}

	// Mark as deposited
	announcement.DepositedPolice = true
	announcement.PoliceOfficeID = &req.PoliceOfficeID
	if err := database.DB.Save(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update announcement"})
		return
	}

	// Log activity
	activity := models.Activity{
		UserID:         &userID,
		Action:         "police.marked_deposited",
		EntityType:     "announcement",
		EntityID:       &announcement.ID,
		AnnouncementID: &announcement.ID,
		Description:    fmt.Sprintf("Announcement '%s' marked as deposited at police office", announcement.Title),
		IPAddress:      c.ClientIP(),
		UserAgent:      c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusOK, gin.H{
		"message":      "Announcement marked as deposited",
		"announcement": announcement,
	})
}

// GetPoliceOffices retrieves all police offices
func (h *PoliceHandler) GetPoliceOffices(c *gin.Context) {
	var offices []models.PoliceOffice
	
	query := database.DB.Where("is_active = ?", true)
	
	// Optional filters
	if country := c.Query("country"); country != "" {
		query = query.Where("country = ?", country)
	}
	if city := c.Query("city"); city != "" {
		query = query.Where("city = ?", city)
	}

	if err := query.Find(&offices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch police offices"})
		return
	}

	c.JSON(http.StatusOK, offices)
}
