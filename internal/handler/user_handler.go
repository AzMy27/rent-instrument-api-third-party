package handler

import (
	"net/http"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	httpmodel "project-rental-alat-musik/internal/model/http"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	usecase domain.UserUsecase
}

func NewUserHandler(usecase domain.UserUsecase) *UserHandler {
	return &UserHandler{usecase: usecase}
}


// Register godoc
// @Summary Register user baru
// @Tags Users
// @Accept json
// @Produce json
// @Param request  body httpmodel.RegisterRequest  true  "Register Payload"
// @Success 201 {object} httpmodel.RegisterResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 409 {object} httpmodel.ErrorResponse
// @Router /register [post]
func (h *UserHandler) Register(c echo.Context) error {
	// 1. Baca JSON request ke var req
	var req httpmodel.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	// 2. Panggil Usecase
	res, err := h.usecase.Register(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, res)
} 


// Login godoc
// @Summary Login user
// @Tags Users
// @Accept json
// @Produce json
// @Param request  body httpmodel.LoginRequest  true  "Login Payload"
// @Success 200 {object}  httpmodel.LoginResponse
// @Failure 400 {object}  httpmodel.ErrorResponse
// @Failure 401 {object}  httpmodel.ErrorResponse
// @Router /login [post]
func (h *UserHandler) Login(c echo.Context) error {
	// 1. Baca JSON request ke var req
	var req httpmodel.LoginRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	res, err := h.usecase.Login(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, res)
}


// GetProfile godoc
// @Summary Lihat profil & saldo deposit user
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpmodel.UserResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Router /profile [get]
func (h *UserHandler) GetProfile(c echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return model.ErrUnauthorized
	}

	res, err := h.usecase.GetProfile(c.Request().Context(), uint(userID))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, res)
}