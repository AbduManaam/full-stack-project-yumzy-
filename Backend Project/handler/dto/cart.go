package dto

type AddToCartRequest struct {
	ProductID uint   `json:"product_id" validate:"required"`
	Quantity  uint   `json:"quantity" validate:"required,min=1"`
	Type      string `json:"type"` // "H" or "F", defaults to "H"
}

type UpdateCartItems struct {
	Quantity uint `json:"quantity" validate:"required,min=1"`
}
