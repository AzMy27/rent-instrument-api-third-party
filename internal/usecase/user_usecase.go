package usecase

import (
	"context"
	"errors"
	"net/mail"
	"os"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	"project-rental-alat-musik/internal/model/entity"
	httpmodel "project-rental-alat-musik/internal/model/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type userUsecase struct {
	repo domain.UserRepository
}

func NewUserUsecase(repo domain.UserRepository) domain.UserUsecase {
	return &userUsecase{repo: repo}
}

func (u *userUsecase) Register(ctx context.Context, req httpmodel.RegisterRequest) (*httpmodel.RegisterResponse, error) {
	// 1. Rapikan & validasi input
	email := strings.TrimSpace(req.Email)
	password := strings.TrimSpace(req.Password)
	if email == "" || len(password) < 6 {
		return nil, model.ErrInvalidInput
	}

	if _, err := mail.ParseAddress(email); err != nil {
		return nil, model.ErrInvalidInput
	}

	// 2. Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 3. Simpan ke database lewat Repository
	user := &entity.User{
		Email: email,
		Password: string(hashed),
		RoleID : 1,
	}
	if err := u.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	// 4. Tampilkan ke RegisterResponse
	return &httpmodel.RegisterResponse{
		Message: "success",
		User: httpmodel.UserResponse{
			ID: user.ID,
			Email: user.Email,
			DepositAmount: user.DepositAmount,
			Role: user.Role.Name,
		},
	}, nil
}
	
func (u *userUsecase)Login(ctx context.Context, req httpmodel.LoginRequest) (*httpmodel.LoginResponse, error) {
	// 1. Rapikan & validasi input
	email := strings.TrimSpace(req.Email)
	password := strings.TrimSpace(req.Password)
	if email == "" || password == "" {
		return nil, model.ErrInvalidInput
	}
	
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, model.ErrInvalidInput
	}

	// 2. Mencari user berdasarkan email
	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, model.ErrNotFound){
			return nil, model.ErrInvalidCredential
		}
		return nil, err
	}

	// 3. Bandingkan password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, model.ErrInvalidCredential
	}

	// 4. Generate JWT token
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"role": user.Role.Name,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return nil, err
	}

	return  &httpmodel.LoginResponse{
		Message: "login success",
		Token: tokenString,
	}, nil
}
	
func (u *userUsecase) GetProfile(ctx context.Context, id uint) (*httpmodel.UserResponse, error) {
	user, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	
	return &httpmodel.UserResponse{
		ID: user.ID,
		Email: user.Email,
		Role: user.Role.Name,
		DepositAmount: user.DepositAmount,
	}, nil
}