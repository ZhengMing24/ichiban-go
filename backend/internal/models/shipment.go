package models

import "time"

const (
	ShipmentStatusPending    = "pending"
	ShipmentStatusProcessing = "processing"
	ShipmentStatusShipped    = "shipped"
	ShipmentStatusDelivered  = "delivered"
)

type Shipment struct {
	ID             string     `gorm:"type:text;primaryKey" json:"id"`
	UserID         string     `gorm:"index;not null" json:"user_id"`
	RecipientName  string     `gorm:"not null" json:"recipient_name"`
	Phone          string     `gorm:"not null" json:"phone"`
	Address        string     `gorm:"not null" json:"address"`
	Note           string     `json:"note"`
	Status         string     `gorm:"not null;default:'pending'" json:"status"`
	Carrier        string     `gorm:"not null;default:''" json:"carrier"`
	TrackingNumber string     `gorm:"not null;default:''" json:"tracking_number"`
	ShippedAt      *time.Time `json:"shipped_at"`
	DeliveredAt    *time.Time `json:"delivered_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
