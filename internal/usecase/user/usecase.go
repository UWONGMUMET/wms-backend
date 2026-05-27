package user

import (
	"context"
	"fmt"
	"time"
	"wms-backend/internal/entity"
	"wms-backend/pkg/jwt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type userUsecase struct {
	userRepo  Repository
	jwtHelper *jwt.JWTHelper
}

func NewUserUseCase(userRepo Repository, jwtHelper *jwt.JWTHelper) UseCase {
	return &userUsecase{
		userRepo:  userRepo,
		jwtHelper: jwtHelper,
	}
}

func (uc *userUsecase) Register(ctx context.Context, req RegisterRequest) (*entity.UserResponse, error) {
	existingUser, err := uc.userRepo.FindByEmail(ctx, req.Email)
	if err != nil && err != entity.ErrNotFound {
		return nil, fmt.Errorf("register: check email: %w", err)
	}
	if existingUser != nil {
		return nil, entity.ErrConflict
	}

	hasehdPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("register: hash password: %w", err)
	}

	now := time.Now()
	user := &entity.User{
		ID: uuid.New().String(),
		Name: req.Name,
		Email: req.Email,
		Password: string(hasehdPassword),
		Role: req.Role,
		IsActive: true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("register: create user: %w", err)
	}

	resp := user.ToResponse()
	return &resp, nil
}

func (uc *userUsecase) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := uc.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		if err == entity.ErrNotFound {
			return nil, entity.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("login: find user: %w", err)
	}

	if !user.IsActive {
		return nil, entity.ErrForbidden
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, entity.ErrInvalidCredentials
	}

	accessToken, err := uc.jwtHelper.GenerateAccessToken(user)
	if err != nil {
		return nil, fmt.Errorf("login: generate access token: %w", err)
	}

	refreshToken, err := uc.jwtHelper.GenerateRefreshToken(user)
	if err != nil {
		return nil, fmt.Errorf("login: generate refresh token: %w", err)
	}

	return &LoginResponse{
		AccessToken: accessToken,
		RefreshToken: refreshToken,
		User: user.ToResponse(),
	}, nil
}

func (uc *userUsecase) GetByID(ctx context.Context, id string) (*entity.UserResponse, error) {
	user, err := uc.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := user.ToResponse()
	return &resp, nil
}

func (uc *userUsecase) RefreshToken(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	claims, err := uc.jwtHelper.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, entity.ErrTokenInvalid
	}

	user, err := uc.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, entity.ErrForbidden
	}

	accessToken, err := uc.jwtHelper.GenerateAccessToken(user)
	if err != nil {
		return nil, fmt.Errorf("refresh token: generate access token: %w", err)
	}

	return &LoginResponse{
		AccessToken: accessToken,
		RefreshToken: refreshToken,
		User: user.ToResponse(),
	}, nil
}