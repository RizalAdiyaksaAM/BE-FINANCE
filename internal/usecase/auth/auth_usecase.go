package auth

import (
	"context"
	"time"

	"BE-FINANCE/internal/domain"

	"github.com/google/uuid"
)

type authUsecase struct {
	userRepo     domain.UserRepository
	companyRepo  domain.CompanyRepository
	cuRepo       domain.CompanyUserRepository
	authRepo     domain.UserAuthRepository
	tokenService domain.TokenService
	cryptoSvc    domain.CryptoService
	txManager    domain.TxManager
	timeout      time.Duration
}

func NewAuthUsecase(
	ur domain.UserRepository,
	cr domain.CompanyRepository,
	cur domain.CompanyUserRepository,
	ar domain.UserAuthRepository,
	ts domain.TokenService,
	cs domain.CryptoService,
	txm domain.TxManager,
	timeout time.Duration,
) domain.AuthUsecase {
	return &authUsecase{
		userRepo:     ur,
		companyRepo:  cr,
		cuRepo:       cur,
		authRepo:     ar,
		tokenService: ts,
		cryptoSvc:    cs,
		txManager:    txm,
		timeout:      timeout,
	}
}

func (u *authUsecase) Register(ctx context.Context, req domain.RegisterInput) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	existing, err := u.userRepo.FindByEmail(ctx, req.Email)
	if err != nil && err != domain.ErrNotFound {
		return domain.ErrInternalServer
	}
	if existing != nil {
		return domain.ErrConflict
	}

	companyExisting, err := u.companyRepo.GetByName(ctx, req.CompanyName)
	if err != nil && err != domain.ErrNotFound {
		return domain.ErrInternalServer
	}
	if companyExisting != nil {
		return domain.ErrConflict
	}

	hashedPassword, err := u.cryptoSvc.HashPasswordFromFE(req.Password)
	if err != nil {
		return domain.ErrInternalServer
	}

	return u.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		user := &domain.User{
			FullName:     req.FullName,
			Username:     req.Username,
			Email:        req.Email,
			PasswordHash: hashedPassword,
			Phone:        req.Phone,
			Address:      req.Address,
			Division:     req.Division,
			Department:   req.Department,
		}

		if err := u.userRepo.Create(txCtx, user); err != nil {
			return err
		}

		company := &domain.Company{Name: req.CompanyName}
		if err := u.companyRepo.Create(txCtx, company); err != nil {
			return err
		}

		cu := &domain.CompanyUser{
			CompanyID: company.ID,
			UserID:    user.ID,
			Role:      domain.RoleAdmin,
			Status:    domain.StatusActive,
		}

		if err := u.cuRepo.Create(txCtx, cu); err != nil {
			return err
		}

		return nil
	})
}

func (u *authUsecase) Login(ctx context.Context, email, encPassword string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	user, err := u.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", domain.ErrInvalidEmail
	}

	if err := u.cryptoSvc.ComparePassword(user.PasswordHash, encPassword); err != nil {
		return "", domain.ErrInvalidPassword
	}

	cu, err := u.cuRepo.GetByUserID(ctx, user.ID)
	if err != nil {
		return "", domain.ErrUnauthorized
	}

	authUUID := uuid.New().String()
	token, exp, err := u.tokenService.GenerateToken(user, cu.Role, cu.CompanyID, authUUID)
	if err != nil {
		return "", domain.ErrInternalServer
	}

	userAuth := &domain.UserAuth{
		UserID:    user.ID,
		AuthUUID:  authUUID,
		ExpiresIn: exp,
		LastLogin: func() *time.Time { t := time.Now(); return &t }(),
	}

	if err := u.authRepo.Create(ctx, userAuth); err != nil {
		return "", domain.ErrInternalServer
	}

	return token, nil
}

func (u *authUsecase) Logout(ctx context.Context, authUUID string) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	if err := u.authRepo.DeleteByAuthUUID(ctx, authUUID); err != nil {
		if err == domain.ErrNotFound {
			return nil
		}
		return err
	}

	return nil
}

func (u *authUsecase) ValidateSession(ctx context.Context, authUUID string, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	ua, err := u.authRepo.GetByAuthUUID(ctx, authUUID)
	if err != nil {
		if err == domain.ErrNotFound {
			return domain.ErrUnauthorized
		}
		return err
	}

	if ua.UserID != userID {
		return domain.ErrUnauthorized
	}

	if ua.ExpiresIn > 0 && time.Now().Unix() > ua.ExpiresIn {
		_ = u.authRepo.DeleteByAuthUUID(ctx, authUUID)
		return domain.ErrUnauthorized
	}

	return nil
}

func (u *authUsecase) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, *domain.Company, *domain.CompanyUser, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, nil, nil, err
	}

	cu, err := u.cuRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, nil, nil, err
	}

	company, err := u.companyRepo.GetByID(ctx, cu.CompanyID)
	if err != nil {
		return nil, nil, nil, err
	}

	return user, company, cu, nil
}

func (u *authUsecase) RefreshToken(ctx context.Context, oldToken string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()

	userID, oldAuthUUID, _, _, err := u.tokenService.ParseTokenClaims(oldToken)
	if err != nil {
		return "", domain.ErrUnauthorized
	}

	ua, err := u.authRepo.GetByAuthUUID(ctx, oldAuthUUID)
	if err != nil {
		return "", domain.ErrUnauthorized
	}
	if ua.UserID != userID {
		return "", domain.ErrUnauthorized
	}

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return "", domain.ErrInternalServer
	}

	cu, err := u.cuRepo.GetByUserID(ctx, userID)
	if err != nil {
		return "", domain.ErrUnauthorized
	}

	newAuthUUID := uuid.New().String()
	token, exp, err := u.tokenService.GenerateToken(user, cu.Role, cu.CompanyID, newAuthUUID)
	if err != nil {
		return "", domain.ErrInternalServer
	}

	_ = u.authRepo.DeleteByAuthUUID(ctx, oldAuthUUID)

	newUserAuth := &domain.UserAuth{
		UserID:    userID,
		AuthUUID:  newAuthUUID,
		ExpiresIn: exp,
		LastLogin: func() *time.Time { t := time.Now(); return &t }(),
	}
	if err := u.authRepo.Create(ctx, newUserAuth); err != nil {
		return "", domain.ErrInternalServer
	}

	return token, nil
}
