package service

import (
	"backend/internal/config"
	"backend/internal/repository"
)

type Services struct {
	Orders            *OrderService
	Offers            *OfferService
	ServiceListings   *ServiceListingService
	Deals             *DealService
	Reviews           *ReviewService
	Auth              *AuthService
	Users             *UserService
	FreelanceProfiles *FreelanceProfileService
}

func New(cfg *config.Config, repos *repository.Repositories) *Services {
	freelanceProfiles := NewFreelanceProfileService(repos.FreelanceProfiles, repos.Reviews, repos.Deals)
	users := NewUserService(repos.Transactor, repos.Users, repos.UserProfiles, freelanceProfiles, repos.Reviews)
	return &Services{
		Orders:            &OrderService{orders: repos.Orders},
		Offers:            &OfferService{tx: repos.Transactor, orders: repos.Orders, offers: repos.Offers, deals: repos.Deals},
		ServiceListings:   &ServiceListingService{listings: repos.ServiceListings, deals: repos.Deals},
		Deals:             &DealService{tx: repos.Transactor, deals: repos.Deals, orders: repos.Orders, reviews: repos.Reviews},
		Reviews:           &ReviewService{tx: repos.Transactor, deals: repos.Deals, reviews: repos.Reviews, users: repos.Users},
		Auth:              NewAuthService(users, cfg.JWTSecret, cfg.AccessTokenTTL),
		Users:             users,
		FreelanceProfiles: freelanceProfiles,
	}
}
