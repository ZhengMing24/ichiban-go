package models

import "time"

// PointAdjustment records a manual point change made by an admin.
type PointAdjustment struct {
	ID           string    `gorm:"type:text;primaryKey" json:"id"`
	UserID       string    `gorm:"index;not null" json:"user_id"`
	AdminID      string    `gorm:"index;not null" json:"admin_id"`
	Delta        int       `gorm:"not null" json:"delta"`
	BalanceAfter int       `gorm:"not null" json:"balance_after"`
	Reason       string    `gorm:"not null" json:"reason"`
	CreatedAt    time.Time `json:"created_at"`
}
