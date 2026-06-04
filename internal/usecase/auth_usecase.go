package usecase

import (
	"fmt"
	"time"
	"wecomerz-be/internal/delivery/http/dto"
	"wecomerz-be/internal/repository"
	"wecomerz-be/pkg/auth"
	"wecomerz-be/pkg/jwt"

	"gorm.io/gorm"
)

type AuthUsecase struct {
	usersRepo        *repository.UsersRepository
	tenantUsersRepo  *repository.TenantUsersRepository
	userSessionsRepo *repository.UserSessionsRepository
}

func NewAuthUsecase(
	usersRepo *repository.UsersRepository,
	tenantUsersRepo *repository.TenantUsersRepository,
	userSessionsRepo *repository.UserSessionsRepository,
) *AuthUsecase {
	return &AuthUsecase{
		usersRepo:        usersRepo,
		tenantUsersRepo:  tenantUsersRepo,
		userSessionsRepo: userSessionsRepo,
	}
}

// Login handles the login logic
func (u *AuthUsecase) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	// Get user with role
	user, userRole, err := u.usersRepo.GetUserWithRole(req.Email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("invalid credential")
		}
		return nil, fmt.Errorf("invalid credential")
	}

	// Check password
	if !auth.CheckPassword(req.Password, user.Password) {
		return nil, fmt.Errorf("invalid credential")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("invalid credential")
	}

	// Determine tenant_id and role based on user role
	var tenantID *string
	var roleName string

	if userRole != nil && userRole.Name == "super_admin" {
		// Super admin: tenant_id is null, role from users table
		tenantID = nil
		roleName = userRole.Name
	} else {
		// Non-super admin: get tenant and role from tenant_users table
		tenantUser, tenantRole, err := u.tenantUsersRepo.GetTenantUserWithRole(user.ID)
		if err != nil {
			return nil, fmt.Errorf("invalid credential")
		}

		tenantID = &tenantUser.TenantID
		if tenantRole != nil {
			roleName = tenantRole.Name
		} else {
			return nil, fmt.Errorf("invalid credential")
		}
	}

	// Generate access token (24 hours)
	accessToken, err := jwt.GenerateAccessToken(user.ID, tenantID, roleName, user.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	// Generate refresh token (14 days)
	refreshToken, err := jwt.GenerateRefreshToken(user.ID, tenantID, roleName, user.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	// Hash refresh token and save to database
	refreshTokenHash := auth.HashRefreshToken(refreshToken)
	expiresAt := time.Now().Add(14 * 24 * time.Hour)

	if err := u.userSessionsRepo.CreateSession(user.ID, refreshTokenHash, expiresAt); err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// RefreshToken handles token refresh logic
func (u *AuthUsecase) RefreshToken(refreshToken string) (*dto.LoginResponse, error) {
	// Validate refresh token
	claims, err := jwt.ValidateToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	// Validate token type must be "refresh"
	if claims.TokenType != "refresh" {
		return nil, fmt.Errorf("invalid credential")
	}

	// Hash refresh token and check in database
	refreshTokenHash := auth.HashRefreshToken(refreshToken)

	// Check if session exists
	session, err := u.userSessionsRepo.GetSessionByUserIDAndHash(claims.UserID, refreshTokenHash)
	if err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	// Check if session is expired
	if session.ExpiresAt.Before(time.Now()) {
		// Delete expired session
		u.userSessionsRepo.DeleteSession(session.ID)
		return nil, fmt.Errorf("invalid credential")
	}

	// Generate new access token (24 hours)
	newAccessToken, err := jwt.GenerateAccessToken(claims.UserID, claims.TenantID, claims.Role, claims.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	// Generate new refresh token (14 days)
	newRefreshToken, err := jwt.GenerateRefreshToken(claims.UserID, claims.TenantID, claims.Role, claims.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	// Update session with new refresh token hash
	newRefreshTokenHash := auth.HashRefreshToken(newRefreshToken)
	newExpiresAt := time.Now().Add(14 * 24 * time.Hour)

	if err := u.userSessionsRepo.UpdateSession(session.ID, newRefreshTokenHash, newExpiresAt); err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	return &dto.LoginResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// Logout handles user logout by deleting all user sessions
func (u *AuthUsecase) Logout(userID string) error {
	return u.userSessionsRepo.DeleteSessionsByUserID(userID)
}
