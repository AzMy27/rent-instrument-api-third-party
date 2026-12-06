package handler

import (
	"net/http"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	httpmodel "project-rental-alat-musik/internal/model/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type RentalHandler struct {
	usecase domain.RentalUsecase
}

func NewRentalHandler(usecase domain.RentalUsecase) *RentalHandler {
	return &RentalHandler{usecase: usecase}
}


// Create godoc
// @Summary Sewa alat musik
// @Tags Rentals
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body httpmodel.RentalRequest true "Rental Payload"
// @Success 201 {object} httpmodel.RentalResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Failure 404 {object} httpmodel.ErrorResponse
// @Router /rent-products [post]
func (h *RentalHandler) Create(c echo.Context) error {
	userId, ok := c.Get("user_id").(uint)
	if !ok {
		return model.ErrUnauthorized
	}

	var req httpmodel.RentalRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	res, err := h.usecase.Create(c.Request().Context(), uint(userId), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, res)
}

// UpdateStatus godoc
// @Summary Kembalikan alat musik & catat kondisi barang (Admin)
// @Tags Rentals
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Rental ID"
// @Param request body httpmodel.ReturnRentalRequest true "Return Conditions Payload"
// @Success 200 {object} httpmodel.RentalResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Failure 403 {object} httpmodel.ErrorResponse
// @Failure 404 {object} httpmodel.ErrorResponse
// @Router /rentals/{id}/return [post]
func (h *RentalHandler) UpdateStatus(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return model.ErrInvalidInput
	}

	var req httpmodel.ReturnRentalRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	res, err := h.usecase.UpdateStatus(c.Request().Context(), uint(id), req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, res)
}

// GetByUserID godoc
// @Summary Lihat riwayat booking / rental user
// @Tags Rentals
// @Produce json
// @Security BearerAuth
// @Success 200 {array}  httpmodel.RentalResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Router /booking-report [get]
func (h *RentalHandler) GetByUserID(c echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok  {
		return model.ErrUnauthorized
	}

	res, err := h.usecase.GetByUserID(c.Request().Context(), userID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, res)
}