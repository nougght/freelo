package service

import (
	"backend/internal/config"
	"backend/internal/repository"
)

type Services struct {
	Wallets           *WalletService
	Notifications     *NotificationService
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
		Wallets:           &WalletService{tx: repos.Transactor, wallets: repos.Wallets},
		Notifications:     &NotificationService{notifications: repos.Notifications},
		Orders:            &OrderService{orders: repos.Orders},
		Offers:            &OfferService{tx: repos.Transactor, orders: repos.Orders, offers: repos.Offers, deals: repos.Deals, notifications: repos.Notifications},
		ServiceListings:   &ServiceListingService{tx: repos.Transactor, listings: repos.ServiceListings, deals: repos.Deals, notifications: repos.Notifications},
		Deals:             &DealService{tx: repos.Transactor, deals: repos.Deals, orders: repos.Orders, reviews: repos.Reviews, escrow: repos.Wallets, notifications: repos.Notifications},
		Reviews:           &ReviewService{tx: repos.Transactor, deals: repos.Deals, reviews: repos.Reviews, users: repos.Users},
		Auth:              NewAuthService(users, cfg.JWTSecret, cfg.AccessTokenTTL),
		Users:             users,
		FreelanceProfiles: freelanceProfiles,
	}
}
