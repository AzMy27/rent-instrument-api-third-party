package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"project-rental-alat-musik/internal/handler"
	"project-rental-alat-musik/internal/middleware"
	"project-rental-alat-musik/internal/model"
	httpmodel "project-rental-alat-musik/internal/model/http"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockUserUsecase struct {
	mock.Mock
}

func (m *MockUserUsecase) Register(ctx context.Context, req httpmodel.RegisterRequest) (*httpmodel.RegisterResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.RegisterResponse), args.Error(1)
}

func (m *MockUserUsecase) Login(ctx context.Context, req httpmodel.LoginRequest) (*httpmodel.LoginResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.LoginResponse), args.Error(1)
}

func (m *MockUserUsecase) GetProfile(ctx context.Context, id uint) (*httpmodel.UserResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.UserResponse), args.Error(1)
}

func setupTestEcho() *echo.Echo {
	e := echo.New()
	e.HTTPErrorHandler = middleware.NewHTTPErrorHandler(logrus.New())
	return e
}

func TestRegister_Success(t *testing.T) {
	mockUC := new(MockUserUsecase)
	h := handler.NewUserHandler(mockUC)
	e := setupTestEcho()
	e.POST("/register", h.Register)

	reqBody := httpmodel.RegisterRequest{Email: "azmi@example.com", Password: "password123"}
	expected := &httpmodel.RegisterResponse{
		Message: "success",
		User:    httpmodel.UserResponse{ID: 1, Email: "azmi@example.com", DepositAmount: 0},
	}
	mockUC.On("Register", mock.Anything, reqBody).Return(expected, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	var res httpmodel.RegisterResponse
	assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	assert.Equal(t, "azmi@example.com", res.User.Email)
	mockUC.AssertExpectations(t)
}

func TestRegister_InvalidJSON(t *testing.T) {
	mockUC := new(MockUserUsecase)
	h := handler.NewUserHandler(mockUC)
	e := setupTestEcho()
	e.POST("/register", h.Register)

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString("{invalid-json"))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLogin_Success(t *testing.T) {
	mockUC := new(MockUserUsecase)
	h := handler.NewUserHandler(mockUC)
	e := setupTestEcho()
	e.POST("/login", h.Login)

	reqBody := httpmodel.LoginRequest{Email: "azmi@example.com", Password: "password123"}
	mockUC.On("Login", mock.Anything, reqBody).Return(&httpmodel.LoginResponse{
		Message: "login success",
		Token:   "mock-jwt-token",
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestLogin_InvalidCredential(t *testing.T) {
	mockUC := new(MockUserUsecase)
	h := handler.NewUserHandler(mockUC)
	e := setupTestEcho()
	e.POST("/login", h.Login)

	reqBody := httpmodel.LoginRequest{Email: "azmi@example.com", Password: "wrong"}
	mockUC.On("Login", mock.Anything, reqBody).Return(nil, model.ErrInvalidCredential)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestGetProfile_Success(t *testing.T) {
	mockUC := new(MockUserUsecase)
	h := handler.NewUserHandler(mockUC)
	e := setupTestEcho()
	e.GET("/profile", h.GetProfile, func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("user_id", uint(1))
			return next(c)
		}
	})

	mockUC.On("GetProfile", mock.Anything, uint(1)).Return(&httpmodel.UserResponse{
		ID:            1,
		Email:         "azmi@example.com",
		DepositAmount: 100000,
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/profile", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}