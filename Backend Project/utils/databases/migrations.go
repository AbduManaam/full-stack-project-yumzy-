package databases

import (
	"backend/internal/domain"
	"log"

	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(
	&domain.User{},
	&domain.Product{},
	&domain.Category{},
	&domain.Address{},      
	&domain.OrderAddress{}, 
	&domain.Order{},
	&domain.OrderItem{},    
	&domain.CartItem{},
	&domain.WishlistItem{},
	&domain.Payment{},
	&domain.RefreshToken{},
)


	if err != nil {
		log.Fatalf("Failed to run auto migration: %v", err)
	}

	log.Println("✅ Database migration completed")
}