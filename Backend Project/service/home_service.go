package service

import (
	"backend/handler/dto"
	"backend/repository"
)

type HomeService struct {
	heroRepo    repository.HeroRepository
	productRepo repository.ProductRepository
	featureRepo repository.FeatureRepository
	reviewRepo  repository.ReviewRepository
}

func NewHomeService(
	heroRepo repository.HeroRepository,
	productRepo repository.ProductRepository,
	featureRepo repository.FeatureRepository,
	reviewRepo repository.ReviewRepository,
) *HomeService {
	return &HomeService{
		heroRepo:    heroRepo,
		productRepo: productRepo,
		featureRepo: featureRepo,
		reviewRepo:  reviewRepo,
	}
}

type HomeResponse struct {
	Hero        *dto.HeroBanner `json:"hero"`
	NewArrivals []*dto.Product  `json:"new_arrivals"`
	Features    []*dto.Feature  `json:"features"`
	Reviews     []*dto.Review   `json:"reviews"`
}

func (s *HomeService) GetHomeData() (*HomeResponse, error) {

	hero, err := s.heroRepo.GetHero()
	if err != nil {
		return nil, err // Hero is critical — fail if unavailable
	}

	products, err := s.productRepo.GetNewArrivals(10)
	if err != nil {
		return nil, err // Products are critical — fail if unavailable
	}

	// Non-critical data sources: log errors and continue with empty slices
	features, err := s.featureRepo.GetAllFeatures()
	if err != nil {
		features = []*dto.Feature{} // degrade gracefully
	}

	reviews, err := s.reviewRepo.GetReviews()
	if err != nil {
		reviews = []*dto.Review{} // degrade gracefully
	}

	return &HomeResponse{
		Hero:        hero,
		NewArrivals: products,
		Features:    features,
		Reviews:     reviews,
	}, nil
}
