package handler

import (
	"net/http"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	httpmodel "project-rental-alat-musik/internal/model/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type InstrumentHandler struct {
	usecase domain.InstrumentUsecase
}

func NewInstrumentHandler(usecase domain.InstrumentUsecase) *InstrumentHandler {
	return &InstrumentHandler{usecase: usecase}
}


// Create godoc
// @Summary Tambah alat musik baru
// @Tags Instruments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body httpmodel.InstrumentRequest  true  "Instrument Payload"
// @Success 201 {object} httpmodel.InstrumentResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Router /instruments [post]
func (h *InstrumentHandler) Create(c echo.Context) error {
	var req httpmodel.InstrumentRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	res, err := h.usecase.Create(c.Request().Context(), req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, res)
}

// GetAll godoc
// @Summary Lihat semua alat musik
// @Tags Instruments
// @Produce json
// @Success 200 {array} httpmodel.InstrumentResponse
// @Router /instruments [get]
func (h *InstrumentHandler) GetAll(c echo.Context) error {
	res, err := h.usecase.GetAll(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, res)
}

// GetByID godoc
// @Summary Lihat detail alat musik
// @Tags Instruments
// @Produce json
// @Param id path int true "Instrument ID"
// @Success 200 {object} httpmodel.InstrumentResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 404 {object} httpmodel.ErrorResponse
// @Router /instruments/{id} [get]
func (h *InstrumentHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0{
		return model.ErrInvalidInput
	}

	res, err := h.usecase.GetByID(c.Request().Context(), uint(id))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, res)
}

// Update godoc
// @Summary Update data alat musik
// @Tags Instruments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Instrument ID"
// @Param request body httpmodel.InstrumentRequest true "Instrument Payload"
// @Success 200 {object} httpmodel.InstrumentResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Failure 404 {object} httpmodel.ErrorResponse
// @Router /instruments/{id} [put]
func (h *InstrumentHandler) Update(c echo.Context) error {
	var req httpmodel.InstrumentRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return model.ErrInvalidInput
	}

	res, err := h.usecase.Update(c.Request().Context(), uint(id),req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, res)
}


// Delete godoc
// @Summary Hapus alat musik
// @Tags Instruments
// @Produce json
// @Security BearerAuth
// @Param id path int true "Instrument ID"
// @Success 200 {object} httpmodel.SuccessResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Failure 404 {object} httpmodel.ErrorResponse
// @Router /instruments/{id} [delete]
func (h *InstrumentHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return model.ErrInvalidInput
	}

	if err := h.usecase.Delete(c.Request().Context(), uint(id)); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, httpmodel.SuccessResponse{
		Message: "instrument deleted",
	})
}

// Repair godoc
// @Summary Pindahkan alat musik yang selesai diperbaiki dari damaged_stock ke stock siap sewa (Admin)
// @Tags Instruments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Instrument ID"
// @Param request body httpmodel.RepairInstrumentRequest true "Repair Payload"
// @Success 200 {object} httpmodel.InstrumentResponse
// @Failure 400 {object} httpmodel.ErrorResponse
// @Failure 401 {object} httpmodel.ErrorResponse
// @Failure 403 {object} httpmodel.ErrorResponse
// @Failure 404 {object} httpmodel.ErrorResponse
// @Router /instruments/{id}/repair [post]
func (h *InstrumentHandler) Repair(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return model.ErrInvalidInput
	}

	var req httpmodel.RepairInstrumentRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	res, err := h.usecase.Repair(c.Request().Context(), uint(id), req)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, res)
}