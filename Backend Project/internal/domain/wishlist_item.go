package domain

import "time"

type WishlistItem struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint `gorm:"index;not null"`
	ProductID uint `gorm:"index;not null"`
	CreatedAt time.Time

	Product *Product `gorm:"foreignKey:ProductID"`
}
