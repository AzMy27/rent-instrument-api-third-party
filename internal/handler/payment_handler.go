package handler

import (
	"net/http"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"

	"github.com/labstack/echo/v4"
)

type PaymentHandler struct {
	usecase domain.PaymentUsecase
}

func NewPaymentHandler(usecase domain.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{usecase: usecase}
}

// CheckStatus godoc
// @Summary Cek status pembayaran sewa Xendit dan konfirmasi booking jika PAID
// @Tags Payments
// @Produce json
// @Security BearerAuth
// @Param external_id path string true "External ID"
// @Success 200 {object} httpmodel.PaymentResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Failure 403 {object} httpmodel.ErrorResponse
// @Failure 404 {object} httpmodel.ErrorResponse
// @Failure 409 {object} httpmodel.ErrorResponse
// @Router /payments/{external_id} [get]
func (h *PaymentHandler) CheckStatus(c echo.Context) error {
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