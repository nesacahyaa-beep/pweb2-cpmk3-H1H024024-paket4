package models

import "time"

type OrderItem struct {
	ID          uint      `gorm:"primaryKey"`
	OrderID     uint      `gorm:"not null;index"`
	MenuID      uint      `gorm:"not null;index"`
	Qty         int       `gorm:"not null"`
	HargaSatuan int64     `gorm:"not null"`
	Subtotal    int64     `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Order       Order     `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Menu        Menu      `gorm:"foreignKey:MenuID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}