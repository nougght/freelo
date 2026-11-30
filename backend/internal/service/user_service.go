package service

import (
	"backend/internal/domain"
	"backend/internal/repository"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// username is part of the /users/by-username/{username} path, so no special characters
var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserRepository interface {
	CreateUser(ctx context.Context, params repository.CreateUserParams) (domain.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
}

type UserProfileRepository interface {
	CreateUserProfile(ctx context.Context, params repository.CreateUserProfileParams) (domain.UserProfile, error)
	GetUserProfileByUserID(ctx context.Context, userID uuid.UUID) (domain.UserProfile, error)
	GetUserProfileByUsername(ctx context.Context, username string) (domain.UserProfile, error)
	UpdateUserProfile(ctx context.Context, userID uuid.UUID, params repository.UpdateUserProfileParams) (domain.UserProfile, error)
}

type FreelanceProfiles interface {
	GetFreelanceProfile(ctx context.Context, userID uuid.UUID) (domain.FreelanceProfile, error)
}

type UserService struct {
	tx                Transactor
	users             UserRepository
	profiles          UserProfileRepository
	freelanceProfiles FreelanceProfiles
	ratings           ProfileRatings
}

func NewUserService(tx Transactor, users UserRepository, profiles UserProfileRepository, freelanceProfiles FreelanceProfiles, ratings ProfileRatings) *UserService {
	return &UserService{tx: tx, users: users, profiles: profiles, freelanceProfiles: freelanceProfiles, ratings: ratings}
}

type CreateUserInput struct {
	Email        string
	PasswordHash string
	Username     string
	DisplayName  string
}

func (s *UserService) CreateUser(ctx context.Context, in CreateUserInput) (domain.User, error) {
	displayName, err := normalizeDisplayName(in.DisplayName)
	if err != nil {
		return domain.User{}, err
	}
	if err := validateUsername(in.Username); err != nil {
		return domain.User{}, err
	}

	var user domain.User
	err = s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		user, err = s.users.CreateUser(ctx, repository.CreateUserParams{
			Email:        in.Email,
			PasswordHash: in.PasswordHash,
		})
		if err != nil {
			return err
		}
		user.Profile, err = s.profiles.CreateUserProfile(ctx, repository.CreateUserProfileParams{
			UserID:      user.ID,
			Username:    in.Username,
			DisplayName: displayName,
		})
		return err
	})
	switch {
	case errors.Is(err, repository.ErrEmailExists):
		return domain.User{}, ErrEmailTaken
	case errors.Is(err, repository.ErrUsernameExists):
		return domain.User{}, ErrUsernameTaken
	case err != nil:
		return domain.User{}, err
	}
	return user, nil
}

func (s *UserService) GetUser(ctx context.Context, id uuid.UUID) (domain.User, error) {
	user, err := s.users.GetUserByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.User{}, ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return s.withProfile(ctx, user)
}

func (s *UserService) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	user, err := s.users.GetUserByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.User{}, ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return s.withProfile(ctx, user)
}

type PublicUserProfile struct {
	Profile          domain.UserProfile
	FreelanceProfile *domain.FreelanceProfile
}

func (s *UserService) GetUserProfile(ctx context.Context, userID uuid.UUID, withFreelanceProfile bool) (PublicUserProfile, error) {
	profile, err := s.profiles.GetUserProfileByUserID(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return PublicUserProfile{}, ErrUserNotFound
	}
	if err != nil {
		return PublicUserProfile{}, err
	}
	return s.publicProfile(ctx, profile, withFreelanceProfile)
}

func (s *UserService) GetUserProfileByUsername(ctx context.Context, username string, withFreelanceProfile bool) (PublicUserProfile, error) {
	profile, err := s.profiles.GetUserProfileByUsername(ctx, username)
	if errors.Is(err, repository.ErrNotFound) {
		return PublicUserProfile{}, ErrUserNotFound
	}
	if err != nil {
		return PublicUserProfile{}, err
	}
	return s.publicProfile(ctx, profile, withFreelanceProfile)
}

func (s *UserService) publicProfile(ctx context.Context, profile domain.UserProfile, withFreelanceProfile bool) (PublicUserProfile, error) {
	profile, err := s.withClientRating(ctx, profile)
	if err != nil {
		return PublicUserProfile{}, err
	}
	result := PublicUserProfile{Profile: profile}
	if !withFreelanceProfile {
		return result, nil
	}
	freelanceProfile, err := s.freelanceProfiles.GetFreelanceProfile(ctx, profile.UserID)
	switch {
	case errors.Is(err, ErrFreelanceProfileNotFound):
		return result, nil
	case err != nil:
		return PublicUserProfile{}, err
	}
	result.FreelanceProfile = &freelanceProfile
	return result, nil
}

type UpdateUserProfileInput struct {
	DisplayName *string
	Username    *string
}

func (s *UserService) UpdateUserProfile(ctx context.Context, userID uuid.UUID, in UpdateUserProfileInput) (domain.UserProfile, error) {
	var params repository.UpdateUserProfileParams
	if in.DisplayName != nil {
		displayName, err := normalizeDisplayName(*in.DisplayName)
		if err != nil {
			return domain.UserProfile{}, err
		}
		params.DisplayName = &displayName
	}
	if in.Username != nil {
		if err := validateUsername(*in.Username); err != nil {
			return domain.UserProfile{}, err
		}
		params.Username = in.Username
	}

	profile, err := s.profiles.UpdateUserProfile(ctx, userID, params)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return domain.UserProfile{}, ErrUserNotFound
	case errors.Is(err, repository.ErrUsernameExists):
		return domain.UserProfile{}, ErrUsernameTaken
	case err != nil:
		return domain.UserProfile{}, err
	}
	return s.withClientRating(ctx, profile)
}

// the profile is created with the user, so a missing one is an integrity error, not not-found
func (s *UserService) withProfile(ctx context.Context, user domain.User) (domain.User, error) {
	profile, err := s.profiles.GetUserProfileByUserID(ctx, user.ID)
	if err != nil {
		return domain.User{}, fmt.Errorf("get profile of user %s: %w", user.ID, err)
	}
	user.Profile, err = s.withClientRating(ctx, profile)
	return user, err
}

func (s *UserService) withClientRating(ctx context.Context, profile domain.UserProfile) (domain.UserProfile, error) {
	rating, err := s.ratings.RatingByRole(ctx, profile.UserID, marketRoleCustomer)
	if err != nil {
		return domain.UserProfile{}, err
	}
	if rating.Count > 0 {
		var previousAverage float64
		if profile.ClientRatingAvg != nil {
			previousAverage = *profile.ClientRatingAvg
		}
		average, count := combineRating(previousAverage, profile.ClientRatingCount, rating)
		profile.ClientRatingAvg = &average
		profile.ClientRatingCount = count
	}
	return profile, nil
}

func normalizeDisplayName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", invalidInput("displayName must not be blank")
	}
	return name, nil
}

func validateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return invalidInput("username must be 3-32 latin letters, digits or underscores")
	}
	return nil
}
