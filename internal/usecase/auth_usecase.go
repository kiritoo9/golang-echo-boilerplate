package usecase

import (
	"fmt"
	"time"
	"wecomerz-be/internal/delivery/http/dto"
	"wecomerz-be/internal/models"
	"wecomerz-be/internal/repository"
	"wecomerz-be/pkg/auth"
	"wecomerz-be/pkg/images"
	"wecomerz-be/pkg/jwt"
	"wecomerz-be/pkg/utils"

	"gorm.io/gorm"
)

type AuthUsecase struct {
	usersRepo          *repository.UsersRepository
	tenantsRepo        *repository.TenantsRepository
	tenantBranchesRepo *repository.TenantBranchesRepository
	tenantUsersRepo    *repository.TenantUsersRepository
	rolesRepo          *repository.RolesRepository
	userSessionsRepo   *repository.UserSessionsRepository
}

func NewAuthUsecase(
	usersRepo *repository.UsersRepository,
	tenantsRepo *repository.TenantsRepository,
	tenantBranchesRepo *repository.TenantBranchesRepository,
	tenantUsersRepo *repository.TenantUsersRepository,
	rolesRepo *repository.RolesRepository,
	userSessionsRepo *repository.UserSessionsRepository,
) *AuthUsecase {
	return &AuthUsecase{
		usersRepo:          usersRepo,
		tenantsRepo:        tenantsRepo,
		tenantBranchesRepo: tenantBranchesRepo,
		tenantUsersRepo:    tenantUsersRepo,
		rolesRepo:          rolesRepo,
		userSessionsRepo:   userSessionsRepo,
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

		tenantIDStr := tenantUser.TenantID.String()
		tenantID = &tenantIDStr
		if tenantRole != nil {
			roleName = tenantRole.Name
		} else {
			return nil, fmt.Errorf("invalid credential")
		}
	}

	// Generate access token (24 hours)
	accessToken, err := jwt.GenerateAccessToken(user.ID.String(), tenantID, roleName, user.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	// Generate refresh token (14 days)
	refreshToken, err := jwt.GenerateRefreshToken(user.ID.String(), tenantID, roleName, user.Email)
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

	// Parse userID from claims
	userID, err := models.ParseUUID(claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid credential")
	}

	// Check if session exists
	session, err := u.userSessionsRepo.GetSessionByUserIDAndHash(userID, refreshTokenHash)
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
	parsedUserID, err := models.ParseUUID(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}
	return u.userSessionsRepo.DeleteSessionsByUserID(parsedUserID)
}

// Register handles user + tenant registration
func (u *AuthUsecase) Register(req dto.RegisterRequest, db *gorm.DB) (*dto.RegisterResponse, error) {
	// Step 1: Check if email already exists
	_, err := u.usersRepo.GetUserByEmail(req.Account.Email)
	if err == nil {
		return nil, fmt.Errorf("email already registered")
	}
	if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}

	// Step 2: Generate tenant code
	tenantCode, err := utils.GenerateRandomString(10)
	if err != nil {
		return nil, fmt.Errorf("failed to generate tenant code: %w", err)
	}

	// Step 3: Process images if provided
	var profilePicturePath, profileBannerPath string
	if req.Tenant.ProfilePicture != "" {
		profilePicturePath, err = images.ProcessBase64Image(req.Tenant.ProfilePicture, tenantCode, "profile_picture")
		if err != nil {
			return nil, fmt.Errorf("failed to process profile picture: %w", err)
		}
	}
	if req.Tenant.ProfileBanner != "" {
		profileBannerPath, err = images.ProcessBase64Image(req.Tenant.ProfileBanner, tenantCode, "profile_banner")
		if err != nil {
			return nil, fmt.Errorf("failed to process profile banner: %w", err)
		}
	}

	// Step 4: Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Step 5: Get owner role
	ownerRole, err := u.rolesRepo.GetRoleByName("owner")
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to get owner role: %w", err)
	}

	// Step 6: Hash password
	hashedPassword, err := auth.HashPassword(req.Account.Password)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Step 7: Create user
	userID := models.NewUUID()
	user := &models.Users{
		ID:       userID,
		RoleID:   nil,
		Email:    req.Account.Email,
		Password: hashedPassword,
		FullName: req.Account.FullName,
		Phone:    req.Account.Phone,
		IsActive: false,
	}
	if err := tx.Create(user).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Step 8: Create tenant
	tenantID := models.NewUUID()
	tenant := &models.Tenants{
		ID:             tenantID,
		Code:           tenantCode,
		Name:           req.Tenant.Name,
		Description:    req.Tenant.Description,
		Address:        req.Tenant.Address,
		Phone:          req.Tenant.Phone,
		Email:          req.Tenant.Email,
		Website:        req.Tenant.Website,
		ProfilePicture: profilePicturePath,
		ProfileBanner:  profileBannerPath,
		IsActive:       false,
	}
	if err := tx.Create(tenant).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	// Step 9: Create default branch "Head Office"
	branchCode, err := utils.GenerateRandomString(10)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to generate branch code: %w", err)
	}

	branchID := models.NewUUID()
	branch := &models.TenantBranches{
		ID:          branchID,
		TenantID:    tenantID,
		Code:        branchCode,
		Name:        "Head Office",
		Description: req.Tenant.Description,
		Address:     req.Tenant.Address,
		Phone:       req.Tenant.Phone,
	}
	if err := tx.Create(branch).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create branch: %w", err)
	}

	// Step 10: Create tenant_users entry with owner role
	tenantUserID := models.NewUUID()
	tenantUser := &models.TenantUsers{
		ID:       tenantUserID,
		TenantID: tenantID,
		UserID:   userID,
		RoleID:   ownerRole.ID,
	}
	if err := tx.Create(tenantUser).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create tenant user: %w", err)
	}

	// Step 11: Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &dto.RegisterResponse{
		Message:    "Registration successful",
		UserID:     userID.String(),
		TenantID:   tenantID.String(),
		TenantCode: tenantCode,
	}, nil
}
