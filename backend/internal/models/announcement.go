package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// AnnouncementType represents the type of announcement
type AnnouncementType string

const (
	TypeLost  AnnouncementType = "lost"
	TypeFound AnnouncementType = "found"
)

// AnnouncementStatus represents the status of an announcement
type AnnouncementStatus string

const (
	StatusActive    AnnouncementStatus = "active"
	StatusRetrieved AnnouncementStatus = "retrieved"
	StatusArchived  AnnouncementStatus = "archived"
)

// Point represents a geographic point (PostGIS)
type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Scan implements sql.Scanner for Point
func (p *Point) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	// PostGIS returns as binary, we'll handle it via GORM hooks
	return nil
}

// Value implements driver.Valuer for Point
func (p Point) Value() (driver.Value, error) {
	if p.Lat == 0 && p.Lng == 0 {
		return nil, nil
	}
	// Return as WKT (Well-Known Text) format for PostGIS
	return fmt.Sprintf("POINT(%f %f)", p.Lng, p.Lat), nil
}

// Announcement represents a lost or found item announcement
type Announcement struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	// Type & Status
	Type   AnnouncementType   `gorm:"type:varchar(10);not null;index" json:"type"`
	Status AnnouncementStatus `gorm:"type:varchar(20);default:'active';index" json:"status"`
	
	// Basic Info
	Title       string `gorm:"not null" json:"title"`
	Description string `gorm:"type:text" json:"description"`
	Category    string `gorm:"index" json:"category"` // e.g., "electronics", "documents", "pets", etc.
	
	// Location
	Country      string  `gorm:"index" json:"country"`
	City         string  `gorm:"index" json:"city"`
	Neighborhood string  `json:"neighborhood,omitempty"`
	Address      string  `json:"address,omitempty"`
	Location     *Point  `gorm:"type:geometry(Point,4326)" json:"location,omitempty"` // PostGIS point
	
	// Dates
	LostFoundDate *time.Time `json:"lost_found_date,omitempty"` // When item was lost/found
	
	// Media
	Images    StringArray `gorm:"type:jsonb" json:"images,omitempty"`    // Array of MinIO URLs
	Documents StringArray `gorm:"type:jsonb" json:"documents,omitempty"` // Array of MinIO URLs
	
	// Contact (masked in public views)
	ContactPhone string `json:"contact_phone,omitempty"`
	ContactEmail string `json:"contact_email,omitempty"`
	
	// Police Integration
	DepositedPolice   bool  `gorm:"default:false;index" json:"deposited_police"`
	PoliceOfficeID    *uint `json:"police_office_id,omitempty"`
	PoliceOfficerNote string `gorm:"type:text" json:"police_officer_note,omitempty"`
	
	// Promotion
	Promoted      bool       `gorm:"default:false;index" json:"promoted"`
	PromotedUntil *time.Time `gorm:"index" json:"promoted_until,omitempty"`
	
	// Owner
	UserID       *uint `json:"user_id,omitempty"` // Null for guest posts
	IsGuestPost  bool  `gorm:"default:false" json:"is_guest_post"`
	GuestEmail   string `json:"guest_email,omitempty"`
	
	// Relations
	User         *User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	PoliceOffice *PoliceOffice `gorm:"foreignKey:PoliceOfficeID" json:"police_office,omitempty"`
	Activities   []Activity   `gorm:"foreignKey:AnnouncementID" json:"-"`
}

// StringArray is a custom type for storing string arrays in JSONB
type StringArray []string

// Scan implements sql.Scanner
func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = []string{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSONB value: %v", value)
	}
	return json.Unmarshal(bytes, s)
}

// Value implements driver.Valuer
func (s StringArray) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "[]", nil
	}
	return json.Marshal(s)
}

// IsPromoted checks if announcement is currently promoted
func (a *Announcement) IsPromoted() bool {
	if !a.Promoted || a.PromotedUntil == nil {
		return false
	}
	return time.Now().Before(*a.PromotedUntil)
}

// CanBeViewedBy checks if announcement can be viewed by given user
func (a *Announcement) CanBeViewedBy(userID *uint, isAdmin bool) bool {
	// Archived items can only be seen by admins
	if a.Status == StatusArchived && !isAdmin {
		return false
	}
	
	// Retrieved items can only be seen by owner or admin
	if a.Status == StatusRetrieved {
		if isAdmin {
			return true
		}
		if userID != nil && a.UserID != nil && *userID == *a.UserID {
			return true
		}
		return false
	}
	
	// Active items are public
	return true
}

// MaskContactInfo returns a copy with masked contact information
func (a *Announcement) MaskContactInfo() {
	if a.ContactPhone != "" {
		// Mask phone: show only last 4 digits
		if len(a.ContactPhone) > 4 {
			a.ContactPhone = "****" + a.ContactPhone[len(a.ContactPhone)-4:]
		}
	}
	if a.ContactEmail != "" {
		// Mask email: show only first 2 chars and domain
		parts := []rune(a.ContactEmail)
		if len(parts) > 5 {
			masked := string(parts[:2]) + "***@"
			for i, ch := range parts {
				if ch == '@' && i+1 < len(parts) {
					masked += string(parts[i+1:])
					break
				}
			}
			a.ContactEmail = masked
		}
	}
}
