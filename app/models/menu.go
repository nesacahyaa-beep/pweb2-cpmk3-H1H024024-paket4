package models

import "time"

type Menu struct {
	ID         uint        `gorm:"primaryKey"`
	Nama       string      `gorm:"size:120;not null"`
	Kategori   string      `gorm:"type:enum('makanan','minuman','snack');not null"`
	Harga      int64       `gorm:"not null"`
	Tersedia   bool        `gorm:"default:true;not null"`
	Foto       *string     `gorm:"size:255"` // nullable
	CreatedAt  time.Time
	UpdatedAt  time.Time
	OrderItems []OrderItem `gorm:"foreignKey:MenuID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}