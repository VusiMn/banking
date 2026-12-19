package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/vusimn/banking-lib/errs"
	"github.com/vusimn/banking/dto"
	serviceMocks "github.com/vusimn/banking/mocks/service"
	"go.uber.org/mock/gomock"
)

func TestTransactionHandlerReturnsBadRequestForMalformedJSON(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	serviceMock := serviceMocks.NewMockTransaction(ctrl)
	handler := TransactionHandler{service: serviceMock}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{"))
	response := httptest.NewRecorder()

	// Act
	handler.NewTransaction(response, request)

	// Assert
	if response.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(response.Body.String(), "Invalid request body") {
		t.Errorf("body = %q, want bad-request message", response.Body.String())
	}
}

func TestTransactionHandlerReturnsCreatedResponse(t *testing.T) {
	// Arrange
	transactionDate := time.Date(2026, time.December, 16, 15, 20, 0, 0, time.UTC)
	ctrl := gomock.NewController(t)
	serviceMock := serviceMocks.NewMockTransaction(ctrl)
	serviceMock.EXPECT().NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "deposit", Amount: 25}).Return(&dto.TransactionResponse{
		TransactionId:   "31",
		AccountId:       "3002",
		NewBalance:      125,
		TransactionType: "deposit",
		TransactionDate: transactionDate,
	}, nil).Times(1)
	handler := TransactionHandler{service: serviceMock}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"transaction_type":"deposit","amount":25}`))
	request = mux.SetURLVars(request, map[string]string{"customer_id": "2001", "account_id": "3002"})
	response := httptest.NewRecorder()

	// Act
	handler.NewTransaction(response, request)

	// Assert
	if response.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", response.Code, http.StatusCreated)
	}
	var got dto.TransactionResponse
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if got.TransactionId != "31" || got.AccountId != "3002" || got.NewBalance != 125 || got.TransactionType != "deposit" || !got.TransactionDate.Equal(transactionDate) {
		t.Errorf("response = %+v, want transaction 31 for account 3002 with balance 125", got)
	}
}

func TestTransactionHandlerUsesServiceErrorStatus(t *testing.T) {
	for _, appError := range []*errs.AppError{
		errs.NewBadRequestError("invalid request"),
		errs.NewNotFoundError("account not found"),
		errs.NewValidationError("insufficient funds"),
		errs.NewUnexpectedError("transaction failed"),
	} {
		t.Run(http.StatusText(appError.Code), func(t *testing.T) {
			// Arrange
			ctrl := gomock.NewController(t)
			serviceMock := serviceMocks.NewMockTransaction(ctrl)
			serviceMock.EXPECT().NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "withdrawal", Amount: 25}).Return(nil, appError).Times(1)
			handler := TransactionHandler{service: serviceMock}
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"transaction_type":"withdrawal","amount":25}`))
			request = mux.SetURLVars(request, map[string]string{"customer_id": "2001", "account_id": "3002"})
			response := httptest.NewRecorder()

			// Act
			handler.NewTransaction(response, request)

			// Assert
			if response.Code != appError.Code {
				t.Errorf("status = %d, want %d", response.Code, appError.Code)
			}
			if !strings.Contains(response.Body.String(), appError.Message) {
				t.Errorf("body = %q, want error message", response.Body.String())
			}
		})
	}
}
