package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"project-rental-alat-musik/internal/handler"
	"project-rental-alat-musik/internal/model"
	httpmodel "project-rental-alat-musik/internal/model/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockPaymentUsecase struct {
	mock.Mock
}

func (m *MockPaymentUsecase) CheckStatus(ctx context.Context, userID uint, externalID string) (*httpmodel.PaymentResponse, error) {
	args := m.Called(ctx, userID, externalID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.PaymentResponse), args.Error(1)
}

func TestCheckPaymentStatus_Success(t *testing.T) {
	mockUC := new(MockPaymentUsecase)
	h := handler.NewPaymentHandler(mockUC)
	e := setupTestEcho()
	e.GET("/payments/:external_id", h.CheckStatus, withAuthUser(1))

	mockUC.On("CheckStatus", mock.Anything, uint(1), "RENTAL-1-123").Return(&httpmodel.PaymentResponse{
		ID:            1,
		RentalID:      1,
		PaymentMethod: "xendit",
		Amount:        200000,
		Status:        "paid",
		PaymentURL:    "https://checkout-staging.xendit.co/web/mock",
		ExternalID:    "RENTAL-1-123",
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/payments/RENTAL-1-123", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestCheckPaymentStatus_AlreadyPaid(t *testing.T) {
	mockUC := new(MockPaymentUsecase)
	h := handler.NewPaymentHandler(mockUC)
	e := setupTestEcho()
	e.GET("/payments/:external_id", h.CheckStatus, withAuthUser(1))

	mockUC.On("CheckStatus", mock.Anything, uint(1), "RENTAL-1-123").Return(nil, model.ErrPaymentAlreadyPaid)

	req := httptest.NewRequest(http.MethodGet, "/payments/RENTAL-1-123", nil) 
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	mockUC.AssertExpectations(t)
}