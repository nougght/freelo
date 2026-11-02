package service

import (
	"backend/internal/config"
	"backend/internal/repository"
)

type Services struct {
	Auth              *AuthService
	Users             *UserService
	FreelanceProfiles *FreelanceProfileService
}

func New(cfg *config.Config, repos *repository.Repositories) *Services {
	freelanceProfiles := NewFreelanceProfileService(repos.FreelanceProfiles)
	users := NewUserService(repos.Transactor, repos.Users, repos.UserProfiles, freelanceProfiles)
	return &Services{
		Auth:              NewAuthService(users, cfg.JWTSecret, cfg.AccessTokenTTL),
		Users:             users,
		FreelanceProfiles: freelanceProfiles,
	}
}
