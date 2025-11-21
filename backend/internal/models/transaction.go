package models

import (
	"time"

	"gorm.io/gorm"
)

// TransactionType represents the type of transaction
type TransactionType string

const (
	TransactionPromotion TransactionType = "promotion"
)

// TransactionStatus represents the transaction status
type TransactionStatus string

const (
	TransactionPending   TransactionStatus = "pending"
	TransactionCompleted TransactionStatus = "completed"
	TransactionFailed    TransactionStatus = "failed"
	TransactionRefunded  TransactionStatus = "refunded"
)

// Transaction represents a financial transaction (e.g., for promotions)
type Transaction struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	// Type & Status
	Type   TransactionType   `gorm:"type:varchar(20);not null" json:"type"`
	Status TransactionStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	
	// Amount
	Amount   float64 `gorm:"not null" json:"amount"`
	Currency string  `gorm:"type:varchar(3);default:'USD'" json:"currency"`
	
	// References
	UserID         uint  `gorm:"not null;index" json:"user_id"`
	AnnouncementID *uint `gorm:"index" json:"announcement_id,omitempty"`
	
	// Payment Details (for future integration)
	PaymentMethod   string `json:"payment_method,omitempty"` // e.g., "stripe", "paypal"
	PaymentID       string `json:"payment_id,omitempty"`     // External payment ID
	PaymentMetadata string `gorm:"type:jsonb" json:"payment_metadata,omitempty"`
	
	// Relations
	User         User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Announcement *Announcement `gorm:"foreignKey:AnnouncementID" json:"announcement,omitempty"`
}

// Activity represents audit logs and activity tracking
type Activity struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	// Actor
	UserID *uint  `gorm:"index" json:"user_id,omitempty"`
	IPAddress string `json:"ip_address,omitempty"`
	UserAgent string `json:"user_agent,omitempty"`
	
	// Action
	Action      string `gorm:"not null;index" json:"action"` // e.g., "user.login", "announcement.created"
	EntityType  string `json:"entity_type,omitempty"`        // e.g., "announcement", "user"
	EntityID    *uint  `json:"entity_id,omitempty"`
	Description string `gorm:"type:text" json:"description,omitempty"`
	
	// Context
	AnnouncementID *uint  `gorm:"index" json:"announcement_id,omitempty"`
	Metadata       string `gorm:"type:jsonb" json:"metadata,omitempty"` // Additional context
	
	// Relations
	User         *User         `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Announcement *Announcement `gorm:"foreignKey:AnnouncementID" json:"announcement,omitempty"`
}
