package models

import (
	"time"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"-"`
	Role     Role   `gorm:"type:varchar(20);default:'user'" json:"role"`
}

type Supplier struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	Name    string `gorm:"not null" json:"name"`
	Email   string `gorm:"not null" json:"email"`
	Address string `json:"address"`
}

type Item struct {
	ID    uint    `gorm:"primaryKey" json:"id"`
	Name  string  `gorm:"not null" json:"name"`
	Stock int     `gorm:"not null;default:0" json:"stock"`
	Price float64 `gorm:"not null" json:"price"`
}

type Purchasing struct {
	ID         uint               `gorm:"primaryKey" json:"id"`
	Date       time.Time          `gorm:"autoCreateTime" json:"date"`
	SupplierID uint               `json:"supplier_id"`
	Supplier   Supplier           `gorm:"foreignKey:SupplierID" json:"supplier"`
	UserID     uint               `json:"user_id"`
	User       User               `gorm:"foreignKey:UserID" json:"user"`
	GrandTotal float64            `json:"grand_total"`
	Details    []PurchasingDetail `gorm:"foreignKey:PurchasingID" json:"details"`
}

type PurchasingDetail struct {
	ID           uint    `gorm:"primaryKey" json:"id"`
	PurchasingID uint    `json:"purchasing_id"`
	ItemID       uint    `json:"item_id"`
	Item         Item    `gorm:"foreignKey:ItemID" json:"item"`
	Qty          int     `json:"qty"`
	SubTotal     float64 `json:"sub_total"`
}
