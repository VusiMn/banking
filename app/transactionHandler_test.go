package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking/errs"
)

type transactionServiceStub struct {
	response *dto.TransactionResponse
	err      *errs.AppError
}

func (s transactionServiceStub) NewTransaction(string, string, dto.NewTransactionRequest) (*dto.TransactionResponse, *errs.AppError) {
	return s.response, s.err
}

func TestTransactionHandlerReturnsBadRequestForMalformedJSON(t *testing.T) {
	handler := TransactionHandler{service: transactionServiceStub{}}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{"))
	response := httptest.NewRecorder()

	handler.NewTransaction(response, request)

	if response.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !strings.Contains(response.Body.String(), "Invalid request body") {
		t.Errorf("body = %q, want bad-request message", response.Body.String())
	}
}

func TestTransactionHandlerReturnsCreatedResponse(t *testing.T) {
	transactionDate := time.Date(2026, time.December, 16, 15, 20, 0, 0, time.UTC)
	handler := TransactionHandler{service: transactionServiceStub{response: &dto.TransactionResponse{
		TransactionId:   "31",
		AccountId:       "3002",
		NewBalance:      125,
		TransactionType: "deposit",
		TransactionDate: transactionDate,
	}}}
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"transaction_type":"deposit","amount":25}`))
	request = mux.SetURLVars(request, map[string]string{"customer_id": "2001", "account_id": "3002"})
	response := httptest.NewRecorder()

	handler.NewTransaction(response, request)

	if response.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", response.Code, http.StatusCreated)
	}
	for _, expected := range []string{
		`"transaction_id":"31"`,
		`"account_id":"3002"`,
		`"new_balance":125`,
		`"transaction_type":"deposit"`,
		`"transaction_date":"2026-12-16T15:20:00Z"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("body = %q, want %s", response.Body.String(), expected)
		}
	}
}

func TestTransactionHandlerUsesServiceErrorStatus(t *testing.T) {
	for _, status := range []int{http.StatusUnprocessableEntity, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			handler := TransactionHandler{service: transactionServiceStub{err: &errs.AppError{Code: status, Message: "transaction failed"}}}
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"transaction_type":"withdrawal","amount":25}`))
			request = mux.SetURLVars(request, map[string]string{"customer_id": "2001", "account_id": "3002"})
			response := httptest.NewRecorder()

			handler.NewTransaction(response, request)

			if response.Code != status {
				t.Errorf("status = %d, want %d", response.Code, status)
			}
			if !strings.Contains(response.Body.String(), "transaction failed") {
				t.Errorf("body = %q, want error message", response.Body.String())
			}
		})
	}
}
