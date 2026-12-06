package handler

import (
	"net/http"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	httpmodel "project-rental-alat-musik/internal/model/http"

	"github.com/labstack/echo/v4"
)

type TopupHandler struct {
	usecase domain.TopupUsecase
}

func NewTopupHandler(usecase domain.TopupUsecase) *TopupHandler {
	return &TopupHandler{usecase: usecase}
}


// Create godoc
// @Summary Buat tagihan top-up saldo via Xendit
// @Tags Topups
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request  body httpmodel.TopupRequest true "Topup Payload"
// @Success 201 {object} httpmodel.TopupResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Router /top-up [post]
func (h *TopupHandler) Create(c echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return model.ErrUnauthorized
	}

	var req httpmodel.TopupRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	res, err := h.usecase.Create(c.Request().Context(), uint(userID), req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, res)
}

// CheckStatus godoc
// @Summary Cek status top-up Xendit dan tambah saldo jika PAID
// @Tags Topups
// @Produce json
// @Security BearerAuth
// @Param external_id path string true "External ID"
// @Success 200 {object} httpmodel.TopupResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Failure 403 {object} httpmodel.ErrorResponse
// @Failure 404 {object} httpmodel.ErrorResponse
// @Router /top-up/{external_id} [get]
func (h *TopupHandler) CheckStatus(c echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return model.ErrUnauthorized
	}

	externalID := c.Param("external_id")
	res, err := h.usecase.CheckStatus(c.Request().Context(), userID, externalID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, res)
}