package models

import "time"

type TopupOrder struct {
	ID              string     `gorm:"type:text;primaryKey" json:"id"`
	MerchantTradeNo string     `gorm:"uniqueIndex;not null" json:"merchant_trade_no"`
	UserID          string     `gorm:"index;not null" json:"user_id"`
	Amount          int        `gorm:"not null" json:"amount"`
	Points          int        `gorm:"not null" json:"points"`
	PaymentMethod   string     `gorm:"not null" json:"payment_method"`
	Status          string     `gorm:"not null" json:"status"`
	ECPayTradeNo    string     `gorm:"column:ecpay_trade_no" json:"ecpay_trade_no"`
	PaidAt          *time.Time `json:"paid_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
