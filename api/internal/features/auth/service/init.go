package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/raghavyuva/nixopus-api/internal/features/auth/storage"
	"github.com/raghavyuva/nixopus-api/internal/features/auth/types"
	"github.com/raghavyuva/nixopus-api/internal/features/logger"
	organization_service "github.com/raghavyuva/nixopus-api/internal/features/organization/service"
	organization_types "github.com/raghavyuva/nixopus-api/internal/features/organization/types"
	shared_types "github.com/raghavyuva/nixopus-api/internal/types"
)

type AuthService struct {
	storage              storage.AuthRepository
	Ctx                  context.Context
	logger               logger.Logger
	organization_service *organization_service.OrganizationService
}

func NewAuthService(
	storage storage.AuthRepository,
	logger logger.Logger,
	orgService *organization_service.OrganizationService,
	ctx context.Context,
) *AuthService {
	return &AuthService{
		storage:              storage,
		logger:               logger,
		Ctx:                  ctx,
		organization_service: orgService,
	}
}

type AuthServiceInterface interface {
	Login(email string, password string) (types.AuthResponse, error)
	Logout(refreshToken string) error
	RefreshToken(refreshToken types.RefreshTokenRequest) (types.AuthResponse, error)
	Register(registrationRequest types.RegisterRequest, userType string) (types.AuthResponse, error)
	ResetPassword(user *shared_types.User, resetPasswordRequest types.ResetPasswordRequest) error
	GeneratePasswordResetLink(user *shared_types.User) (*shared_types.User, string, error)
	GetUserByResetToken(token string) (*shared_types.User, error)
	GenerateVerificationToken(userID string) (string, error)
	VerifyToken(token string) (string, error)
	MarkEmailAsVerified(userID string) error
	GetUserByID(userID string) (*shared_types.User, error)
	IsAdminRegistered() (bool, error)
	SetupTwoFactor(user *shared_types.User) (types.TwoFactorSetupResponse, error)
	VerifyTwoFactor(user *shared_types.User, code string) error
	DisableTwoFactor(user *shared_types.User) error
	VerifyTwoFactorCode(user *shared_types.User, code string) error
	GetUserByEmail(email string) (*shared_types.User, error)
	CreateOrUpdateUserFromToken(zitadelID, email, username string) (*shared_types.User, error)
}

func (s *AuthService) GetUserByEmail(email string) (*shared_types.User, error) {
	return s.storage.FindUserByEmail(email)
}

func (s *AuthService) CreateOrUpdateUserFromToken(zitadelID, email, username string) (*shared_types.User, error) {
	user, err := s.storage.FindUserByZitadelID(zitadelID)
	if err == nil && user != nil {
		return user, nil
	}

	// User does not exist, so create them
	newUser := &shared_types.User{
		ID:            uuid.New(),
		ZitadelUserID: zitadelID,
		Email:         email,
		Username:      username,
		IsVerified:    true, // Assume verified as they come from Zitadel
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Check if this is the first user, and if so, make them an admin
	adminRegistered, err := s.IsAdminRegistered()
	if err != nil {
		return nil, err
	}
	if !adminRegistered {
		newUser.Type = shared_types.UserTypeAdmin
	} else {
		newUser.Type = shared_types.UserTypeUser
	}

	tx, err := s.storage.BeginTx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	txStorage := s.storage.WithTx(tx)
	if err := txStorage.CreateUser(newUser); err != nil {
		return nil, err
	}

	// If the new user is an admin, create a default organization
	if newUser.Type == shared_types.UserTypeAdmin {
		orgRequest := &organization_types.CreateOrganizationRequest{
			Name:        newUser.Username + "'s Team",
			Description: "My Team",
		}
		org, err := s.organization_service.CreateOrganization(orgRequest, tx)
		if err != nil {
			return nil, err
		}

		userOrg := organization_types.AddUserToOrganizationRequest{
			OrganizationID: org.ID.String(),
			UserID:         newUser.ID.String(),
		}
		if err := s.organization_service.AddUserToOrganization(userOrg, tx); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return newUser, nil
}
