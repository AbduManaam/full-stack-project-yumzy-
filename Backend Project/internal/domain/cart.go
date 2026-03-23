package domain

import "time"

type Cart struct {
	ID        uint       `gorm:"primaryKey"`
	UserID    uint       `gorm:"index;not null"`
	Items     []CartItem `gorm:"foreignKey:CartID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CartItem struct {
	ID        uint   `gorm:"primaryKey"`
	CartID    uint   `gorm:"index;not null"`
	ProductID uint   `gorm:"index;not null"`
	Quantity  uint   `gorm:"not null;check:quantity>0"`
	Type      string `gorm:"not null;default:'H'"` // "H" (Half) or "F" (Full)
	CreatedAt time.Time
	UpdatedAt time.Time

	Product Product `gorm:"foreignKey:ProductID"`
}

const (
	MaxCartItems          = 20
	MaxQuantityPerProduct = 10
)
