package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"project-rental-alat-musik/internal/handler"
	"project-rental-alat-musik/internal/model"
	httpmodel "project-rental-alat-musik/internal/model/http"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockInstrumentUsecase struct {
	mock.Mock
}

func (m *MockInstrumentUsecase) Create(ctx context.Context, req httpmodel.InstrumentRequest) (*httpmodel.InstrumentResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.InstrumentResponse), args.Error(1)
}

func (m *MockInstrumentUsecase) GetAll(ctx context.Context) ([]httpmodel.InstrumentResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]httpmodel.InstrumentResponse), args.Error(1)
}

func (m *MockInstrumentUsecase) GetByID(ctx context.Context, id uint) (*httpmodel.InstrumentResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.InstrumentResponse), args.Error(1)
}

func (m *MockInstrumentUsecase) Update(ctx context.Context, id uint, req httpmodel.InstrumentRequest) (*httpmodel.InstrumentResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.InstrumentResponse), args.Error(1)
}

func (m *MockInstrumentUsecase) Delete(ctx context.Context, id uint) error {
	return m.Called(ctx, id).Error(0)
}

func (m *MockInstrumentUsecase) Repair(ctx context.Context, id uint, req httpmodel.RepairInstrumentRequest) (*httpmodel.InstrumentResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.InstrumentResponse), args.Error(1)
}

func TestGetAllInstruments_Success(t *testing.T) {
	mockUC := new(MockInstrumentUsecase)
	h := handler.NewInstrumentHandler(mockUC)
	e := setupTestEcho()
	e.GET("/instruments", h.GetAll)

	mockUC.On("GetAll", mock.Anything).Return([]httpmodel.InstrumentResponse{
		{ID: 1, Name: "Fender Stratocaster", Category: "gitar", Stock: 3, Cost: 100000},
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/instruments", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestGetInstrumentByID_Success(t *testing.T) {
	mockUC := new(MockInstrumentUsecase)
	h := handler.NewInstrumentHandler(mockUC)
	e := setupTestEcho()
	e.GET("/instruments/:id", h.GetByID)

	mockUC.On("GetByID", mock.Anything, uint(1)).Return(&httpmodel.InstrumentResponse{
		ID: 1, Name: "Fender Stratocaster", Category: "gitar", Stock: 3, Cost: 100000,
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/instruments/1", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestGetInstrumentByID_NotFound(t *testing.T) {
	mockUC := new(MockInstrumentUsecase)
	h := handler.NewInstrumentHandler(mockUC)
	e := setupTestEcho()
	e.GET("/instruments/:id", h.GetByID)

	mockUC.On("GetByID", mock.Anything, uint(99)).Return(nil, model.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/instruments/99", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestCreateInstrument_Success(t *testing.T) {
	mockUC := new(MockInstrumentUsecase)
	h := handler.NewInstrumentHandler(mockUC)
	e := setupTestEcho()
	e.POST("/instruments", h.Create)

	reqBody := httpmodel.InstrumentRequest{Name: "Yamaha Drum", Category: "drum", Stock: 2, Cost: 200000}
	mockUC.On("Create", mock.Anything, reqBody).Return(&httpmodel.InstrumentResponse{
		ID: 1, Name: "Yamaha Drum", Category: "drum", Stock: 2, Cost: 200000,
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/instruments", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestUpdateInstrument_Success(t *testing.T) {
	mockUC := new(MockInstrumentUsecase)
	h := handler.NewInstrumentHandler(mockUC)
	e := setupTestEcho()
	e.PUT("/instruments/:id", h.Update)

	reqBody := httpmodel.InstrumentRequest{Name: "Yamaha Drum Pro", Category: "drum", Stock: 4, Cost: 250000}
	mockUC.On("Update", mock.Anything, uint(1), reqBody).Return(&httpmodel.InstrumentResponse{
		ID: 1, Name: "Yamaha Drum Pro", Category: "drum", Stock: 4, Cost: 250000,
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/instruments/1", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestDeleteInstrument_Success(t *testing.T) {
	mockUC := new(MockInstrumentUsecase)
	h := handler.NewInstrumentHandler(mockUC)
	e := setupTestEcho()
	e.DELETE("/instruments/:id", h.Delete)

	mockUC.On("Delete", mock.Anything, uint(1)).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/instruments/1", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestRepairInstrument_Success(t *testing.T) {
	mockUC := new(MockInstrumentUsecase)
	h := handler.NewInstrumentHandler(mockUC)
	e := setupTestEcho()
	e.POST("/instruments/:id/repair", h.Repair)

	reqBody := httpmodel.RepairInstrumentRequest{Quantity: 1}
	mockUC.On("Repair", mock.Anything, uint(1), reqBody).Return(&httpmodel.InstrumentResponse{
		ID: 1, Name: "Fender Stratocaster", Category: "gitar", Stock: 3, DamagedStock: 0, Condition: "good",
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/instruments/1/repair", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}