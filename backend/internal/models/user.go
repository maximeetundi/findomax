package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserRole represents user role types
type UserRole string

const (
	RoleUser   UserRole = "user"
	RoleAdmin  UserRole = "admin"
	RolePolice UserRole = "police"
)

// User represents a user in the system
type User struct {
	ID                uint           `gorm:"primarykey" json:"id"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
	
	// Basic info
	Email             string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash      string    `gorm:"not null" json:"-"`
	Role              UserRole  `gorm:"type:varchar(20);default:'user'" json:"role"`
	
	// Profile
	FirstName         string    `json:"first_name,omitempty"`
	LastName          string    `json:"last_name,omitempty"`
	Phone             string    `json:"phone,omitempty"`
	PreferredLanguage string    `gorm:"type:varchar(5);default:'en'" json:"preferred_language"`
	
	// Status & verification
	IsActive          bool      `gorm:"default:true" json:"is_active"`
	VerifiedByAdmin   bool      `gorm:"default:false" json:"verified_by_admin"` // For police accounts
	EmailVerified     bool      `gorm:"default:false" json:"email_verified"`
	
	// Relations
	Announcements     []Announcement `gorm:"foreignKey:UserID" json:"-"`
	Activities        []Activity     `gorm:"foreignKey:UserID" json:"-"`
}

// SetPassword hashes and sets the user password
func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

// CheckPassword verifies if the provided password matches the hash
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// IsPoliceVerified checks if user is verified police officer
func (u *User) IsPoliceVerified() bool {
	return u.Role == RolePolice && u.VerifiedByAdmin
}

// OTPCode represents OTP codes for admin/police login
type OTPCode struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	Email     string    `gorm:"index;not null" json:"email"`
	Code      string    `gorm:"not null" json:"-"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	Used      bool      `gorm:"default:false" json:"used"`
}

// PasswordReset represents password reset tokens
type PasswordReset struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	UserID    uint      `gorm:"not null" json:"user_id"`
	Token     string    `gorm:"uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	Used      bool      `gorm:"default:false" json:"used"`
	
	User      User      `gorm:"foreignKey:UserID" json:"-"`
}
