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

type MockRentalUsecase struct {
	mock.Mock
}

func (m *MockRentalUsecase) Create(ctx context.Context, userID uint, req httpmodel.RentalRequest) (*httpmodel.RentalResponse, error) {
	args := m.Called(ctx, userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.RentalResponse), args.Error(1)
}

func (m *MockRentalUsecase) UpdateStatus(ctx context.Context, rentalID uint, req httpmodel.ReturnRentalRequest) (*httpmodel.RentalResponse, error) {
	args := m.Called(ctx, rentalID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.RentalResponse), args.Error(1)
}

func (m *MockRentalUsecase) GetByUserID(ctx context.Context, userID uint) ([]httpmodel.RentalResponse, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]httpmodel.RentalResponse), args.Error(1)
}

func withAuthUser(userID uint) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("user_id", userID)
			return next(c)
		}
	}
}

func TestRentInstrument_Success(t *testing.T) {
	mockUC := new(MockRentalUsecase)
	h := handler.NewRentalHandler(mockUC)
	e := setupTestEcho()
	e.POST("/rent-products", h.Create, withAuthUser(1))

	reqBody := httpmodel.RentalRequest{
		PaymentMethod: "deposit",
		Items:         []httpmodel.RentalItemRequest{{InstrumentID: 1, Quantity: 1, RentalDays: 2}},
	}
	mockUC.On("Create", mock.Anything, uint(1), reqBody).Return(&httpmodel.RentalResponse{
		ID: 1, TotalCost: 50000, PaymentMethod: "deposit", Status: "booked",
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/rent-products", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestRentInstrument_InsufficientDeposit(t *testing.T) {
	mockUC := new(MockRentalUsecase)
	h := handler.NewRentalHandler(mockUC)
	e := setupTestEcho()
	e.POST("/rent-products", h.Create, withAuthUser(1))

	reqBody := httpmodel.RentalRequest{
		PaymentMethod: "deposit",
		Items:         []httpmodel.RentalItemRequest{{InstrumentID: 1, Quantity: 2, RentalDays: 5}},
	}
	mockUC.On("Create", mock.Anything, uint(1), reqBody).Return(nil, model.ErrInsufficientDeposit)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/rent-products", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestReturnRental_Success(t *testing.T) {
	mockUC := new(MockRentalUsecase)
	h := handler.NewRentalHandler(mockUC)
	e := setupTestEcho()
	e.POST("/rentals/:id/return", h.UpdateStatus)

	reqBody := httpmodel.ReturnRentalRequest{
		Items: []httpmodel.ReturnItemCondition{{RentalItemID: 1, Condition: "good"}},
	}
	mockUC.On("UpdateStatus", mock.Anything, uint(1), reqBody).Return(&httpmodel.RentalResponse{
		ID: 1, Status: "returned",
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/rentals/1/return", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestGetBookingReport_Success(t *testing.T) {
	mockUC := new(MockRentalUsecase)
	h := handler.NewRentalHandler(mockUC)
	e := setupTestEcho()
	e.GET("/booking-report", h.GetByUserID, withAuthUser(1))

	mockUC.On("GetByUserID", mock.Anything, uint(1)).Return([]httpmodel.RentalResponse{
		{ID: 1, Status: "booked"},
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/booking-report", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}