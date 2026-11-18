package models

import "time"

type Order struct {
	ID            uint        `gorm:"primaryKey"`
	Kode          string      `gorm:"size:30;uniqueIndex;not null"`
	NamaPelanggan string      `gorm:"size:120;not null"`
	Meja          string      `gorm:"size:20;not null"`
	Status        string      `gorm:"type:enum('baru','diproses','selesai','batal');default:'baru';not null"`
	Total         int64       `gorm:"not null;default:0"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	OrderItems    []OrderItem `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}