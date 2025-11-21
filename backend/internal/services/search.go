package services

import (
	"fmt"
	"math"

	"findomax/backend/internal/models"

	"gorm.io/gorm"
)

// SearchService handles announcement search operations
type SearchService struct {
	db *gorm.DB
}

// NewSearchService creates a new search service instance
func NewSearchService(db *gorm.DB) *SearchService {
	return &SearchService{db: db}
}

// SearchFilters represents search filter options
type SearchFilters struct {
	Type          string  // "lost" or "found"
	Category      string
	Country       string
	City          string
	Neighborhood  string
	DepositedPolice bool
	Promoted      bool
	
	// Date range
	DateFrom      *string
	DateTo        *string
	
	// Geolocation
	Latitude      *float64
	Longitude     *float64
	RadiusKM      *float64
	
	// Pagination
	Page          int
	PerPage       int
	
	// Sorting
	SortBy        string // "created_at", "promoted", "distance"
	SortOrder     string // "asc", "desc"
}

// SearchResult represents search results with metadata
type SearchResult struct {
	Announcements []models.Announcement `json:"announcements"`
	Total         int64                 `json:"total"`
	Page          int                   `json:"page"`
	PerPage       int                   `json:"per_page"`
	TotalPages    int                   `json:"total_pages"`
}

// Search performs a filtered search on announcements
func (s *SearchService) Search(filters SearchFilters) (*SearchResult, error) {
	query := s.db.Model(&models.Announcement{}).
		Preload("User").
		Preload("PoliceOffice").
		Where("status = ?", models.StatusActive)

	// Apply filters
	if filters.Type != "" {
		query = query.Where("type = ?", filters.Type)
	}
	if filters.Category != "" {
		query = query.Where("category = ?", filters.Category)
	}
	if filters.Country != "" {
		query = query.Where("country = ?", filters.Country)
	}
	if filters.City != "" {
		query = query.Where("city = ?", filters.City)
	}
	if filters.Neighborhood != "" {
		query = query.Where("neighborhood = ?", filters.Neighborhood)
	}
	if filters.DepositedPolice {
		query = query.Where("deposited_police = ?", true)
	}
	if filters.Promoted {
		query = query.Where("promoted = ? AND promoted_until > NOW()", true)
	}

	// Date range filter
	if filters.DateFrom != nil {
		query = query.Where("lost_found_date >= ?", *filters.DateFrom)
	}
	if filters.DateTo != nil {
		query = query.Where("lost_found_date <= ?", *filters.DateTo)
	}

	// Geolocation filter using PostGIS
	if filters.Latitude != nil && filters.Longitude != nil && filters.RadiusKM != nil {
		// Use ST_DWithin for radius search (PostGIS)
		// Note: We need to convert radius from KM to meters and use geography type
		radiusMeters := *filters.RadiusKM * 1000
		point := fmt.Sprintf("ST_SetSRID(ST_MakePoint(%f, %f), 4326)", *filters.Longitude, *filters.Latitude)
		
		query = query.Where(
			"ST_DWithin(location::geography, ?::geography, ?)",
			gorm.Expr(point),
			radiusMeters,
		)
		
		// Add distance calculation for sorting
		query = query.Select(
			"announcements.*",
			fmt.Sprintf("ST_Distance(location::geography, %s::geography) as distance", point),
		)
	}

	// Count total results
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count results: %w", err)
	}

	// Apply sorting
	switch filters.SortBy {
	case "distance":
		if filters.Latitude != nil && filters.Longitude != nil {
			query = query.Order("distance ASC")
		} else {
			query = query.Order("created_at DESC")
		}
	case "promoted":
		// Promoted items first, then by creation date
		query = query.Order("promoted DESC, promoted_until DESC, created_at DESC")
	default:
		// Default: promoted first, then by creation date
		query = query.Order("promoted DESC, created_at DESC")
	}
	
	if filters.SortOrder == "asc" {
		query = query.Order("created_at ASC")
	}

	// Pagination
	page := filters.Page
	if page < 1 {
		page = 1
	}
	perPage := filters.PerPage
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100 // Max 100 items per page
	}

	offset := (page - 1) * perPage
	query = query.Offset(offset).Limit(perPage)

	// Execute query
	var announcements []models.Announcement
	if err := query.Find(&announcements).Error; err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(total) / float64(perPage)))

	return &SearchResult{
		Announcements: announcements,
		Total:         total,
		Page:          page,
		PerPage:       perPage,
		TotalPages:    totalPages,
	}, nil
}

// GetNearby finds announcements near a location
func (s *SearchService) GetNearby(lat, lng, radiusKM float64, limit int) ([]models.Announcement, error) {
	radiusMeters := radiusKM * 1000
	point := fmt.Sprintf("ST_SetSRID(ST_MakePoint(%f, %f), 4326)", lng, lat)

	var announcements []models.Announcement
	err := s.db.Where("status = ?", models.StatusActive).
		Where(
			"ST_DWithin(location::geography, ?::geography, ?)",
			gorm.Expr(point),
			radiusMeters,
		).
		Order(fmt.Sprintf("ST_Distance(location::geography, %s::geography)", point)).
		Limit(limit).
		Preload("User").
		Preload("PoliceOffice").
		Find(&announcements).Error

	if err != nil {
		return nil, fmt.Errorf("failed to find nearby announcements: %w", err)
	}

	return announcements, nil
}

// GetPromoted returns currently promoted announcements
func (s *SearchService) GetPromoted(limit int) ([]models.Announcement, error) {
	var announcements []models.Announcement
	err := s.db.Where("status = ?", models.StatusActive).
		Where("promoted = ? AND promoted_until > NOW()", true).
		Order("promoted_until DESC").
		Limit(limit).
		Preload("User").
		Preload("PoliceOffice").
		Find(&announcements).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get promoted announcements: %w", err)
	}

	return announcements, nil
}
