package models

import "time"

type Product struct {
	ID            string    `gorm:"type:text;primaryKey" json:"id"`
	Title         string    `gorm:"not null;default:''" json:"title"`
	Category      string    `gorm:"not null;default:''" json:"category"`
	Description   string    `gorm:"not null;default:''" json:"description"`
	Price         int       `gorm:"not null" json:"price"`
	OriginalPrice *int      `json:"original_price"`
	Status        string    `gorm:"not null;default:'現貨'" json:"status"`
	CoverGradient string    `gorm:"not null;default:''" json:"cover_gradient"`
	Icon          string    `gorm:"not null;default:''" json:"icon"`
	ImageURL      string    `gorm:"not null;default:''" json:"image_url"`
	IsHot         bool      `gorm:"not null;default:false" json:"is_hot"`
	IsNew         bool      `gorm:"not null;default:false" json:"is_new"`
	SaleStart     string    `gorm:"not null;default:''" json:"sale_start"`
	SaleEnd       string    `gorm:"not null;default:''" json:"sale_end"`
	IsPublished   bool      `gorm:"not null;default:false" json:"is_published"`
	SortOrder     int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
