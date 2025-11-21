package models

import (
	"time"

	"gorm.io/gorm"
)

// PoliceOffice represents a police station/office
type PoliceOffice struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	// Basic Info
	Name        string `gorm:"not null" json:"name"`
	Code        string `gorm:"uniqueIndex" json:"code,omitempty"` // Official police office code
	
	// Location
	Country      string `gorm:"index" json:"country"`
	City         string `gorm:"index" json:"city"`
	Address      string `json:"address"`
	Location     *Point `gorm:"type:geometry(Point,4326)" json:"location,omitempty"`
	
	// Contact
	Phone        string `json:"phone,omitempty"`
	Email        string `json:"email,omitempty"`
	WorkingHours string `json:"working_hours,omitempty"` // e.g., "Mon-Fri: 8am-6pm"
	
	// Status
	IsActive     bool   `gorm:"default:true" json:"is_active"`
	
	// Relations
	Announcements []Announcement `gorm:"foreignKey:PoliceOfficeID" json:"-"`
}
