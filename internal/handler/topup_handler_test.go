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

type MockTopupUsecase struct {
	mock.Mock
}

func (m *MockTopupUsecase) Create(ctx context.Context, userID uint, req httpmodel.TopupRequest) (*httpmodel.TopupResponse, error) {
	args := m.Called(ctx, userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.TopupResponse), args.Error(1)
}

func (m *MockTopupUsecase) CheckStatus(ctx context.Context, userID uint, externalID string) (*httpmodel.TopupResponse, error) {
	args := m.Called(ctx, userID, externalID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*httpmodel.TopupResponse), args.Error(1)
}

func TestCreateTopup_Success(t *testing.T) {
	mockUC := new(MockTopupUsecase)
	h := handler.NewTopupHandler(mockUC)
	e := setupTestEcho()
	e.POST("/top-up", h.Create, withAuthUser(1))

	reqBody := httpmodel.TopupRequest{Amount: 100000}
	mockUC.On("Create", mock.Anything, uint(1), reqBody).Return(&httpmodel.TopupResponse{
		Message:    "topup created",
		TopupID:    1,
		Amount:     100000,
		Status:     "pending",
		PaymentURL: "https://checkout-staging.xendit.co/web/mock",
		ExternalID: "TOPUP-1-123",
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/top-up", bytes.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	mockUC.AssertExpectations(t)
}

func TestCheckTopupStatus_NotFound(t *testing.T) {
	mockUC := new(MockTopupUsecase)
	h := handler.NewTopupHandler(mockUC)
	e := setupTestEcho()
	e.GET("/top-up/:external_id", h.CheckStatus, withAuthUser(1))

	mockUC.On("CheckStatus", mock.Anything, uint(1), "INVALID-ID").Return(nil, model.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/top-up/INVALID-ID", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	mockUC.AssertExpectations(t)
}