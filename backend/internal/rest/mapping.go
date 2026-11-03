package rest

import (
	"backend/internal/domain"
	"backend/internal/rest/gen"
	"backend/internal/service"
)

func toUser(u domain.User) gen.User {
	return gen.User{
		Id:        u.ID,
		Email:     u.Email,
		Profile:   toUserProfile(u.Profile),
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func toUserProfile(p domain.UserProfile) gen.UserProfile {
	return gen.UserProfile{
		Id:                p.UserID,
		Username:          p.Username,
		DisplayName:       p.DisplayName,
		ClientRatingAvg:   p.ClientRatingAvg,
		ClientRatingCount: p.ClientRatingCount,
	}
}

func toPublicUserProfile(p service.PublicUserProfile) gen.PublicUserProfile {
	result := gen.PublicUserProfile{
		Id:                p.Profile.UserID,
		Username:          p.Profile.Username,
		DisplayName:       p.Profile.DisplayName,
		ClientRatingAvg:   p.Profile.ClientRatingAvg,
		ClientRatingCount: p.Profile.ClientRatingCount,
	}
	if p.FreelanceProfile != nil {
		freelanceProfile := toFreelanceProfile(*p.FreelanceProfile)
		result.FreelanceProfile = &freelanceProfile
	}
	return result
}

func toFreelanceProfile(p domain.FreelanceProfile) gen.FreelanceProfile {
	return gen.FreelanceProfile{
		Id:              p.UserID,
		BioShort:        p.BioShort,
		Bio:             p.Bio,
		RatingAvg:       p.RatingAvg,
		RatingCount:     p.RatingCount,
		OrdersCompleted: p.OrdersCompleted,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
}
