package dto

type ProductListQuery struct {
	CategoryID       *uint    `query:"category_id"`
	Sort             string   `query:"sort"`
	Order            string   `query:"order"`
	Search           string   `query:"search"`
	Page             int      `query:"page"`
	Limit            int      `query:"limit"`
	MinPrice         *float64 `query:"min_price"`
	MaxPrice         *float64 `query:"max_price"`
	OnlyActiveOffers bool     `query:"only_active_offers"`
	ShowInactive     bool     `query:"show_inactive"`
	IsActive         *bool    `query:"is_active"`
}
