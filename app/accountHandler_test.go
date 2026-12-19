package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/vusimn/banking-lib/errs"
	"github.com/vusimn/banking/dto"
	serviceMocks "github.com/vusimn/banking/mocks/service"
	"go.uber.org/mock/gomock"
)

func TestAccountHandlerCreatesAccountFromRequest(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	serviceMock := serviceMocks.NewMockAccount(ctrl)
	wantRequest := dto.NewAccountRequest{CustomerId: "2001", AccountType: "saving", Amount: 5000}
	serviceMock.EXPECT().NewAccount(wantRequest).Return(&dto.NewAccountResponse{AccountId: "3002"}, nil).Times(1)
	handler := AccountHandler{service: serviceMock}
	request := httptest.NewRequest(http.MethodPost, "/customers/2001/account", strings.NewReader(`{"customer_id":"9999","account_type":"saving","amount":5000}`))
	request = mux.SetURLVars(request, map[string]string{"customer_id": "2001"})
	response := httptest.NewRecorder()

	// Act
	handler.NewAccount(response, request)

	// Assert
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusCreated)
	}
	var got dto.NewAccountResponse
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if got.AccountId != "3002" {
		t.Errorf("account ID = %q, want %q", got.AccountId, "3002")
	}
}

func TestAccountHandlerReturnsBadRequestForMalformedJSON(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	serviceMock := serviceMocks.NewMockAccount(ctrl)
	handler := AccountHandler{service: serviceMock}
	request := httptest.NewRequest(http.MethodPost, "/customers/2001/account", strings.NewReader("{"))
	response := httptest.NewRecorder()

	// Act
	handler.NewAccount(response, request)

	// Assert
	if response.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	var message string
	if err := json.NewDecoder(response.Body).Decode(&message); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if !strings.Contains(message, "unexpected EOF") {
		t.Errorf("error message = %q, want malformed JSON detail", message)
	}
}

func TestAccountHandlerReturnsServiceErrorStatusAndMessage(t *testing.T) {
	for _, appError := range []*errs.AppError{
		errs.NewValidationError("invalid account request"),
		errs.NewNotFoundError("customer not found"),
		errs.NewUnexpectedError("could not create account"),
	} {
		t.Run(http.StatusText(appError.Code), func(t *testing.T) {
			// Arrange
			ctrl := gomock.NewController(t)
			serviceMock := serviceMocks.NewMockAccount(ctrl)
			serviceMock.EXPECT().NewAccount(dto.NewAccountRequest{CustomerId: "2001", AccountType: "saving", Amount: 5000}).Return(nil, appError).Times(1)
			handler := AccountHandler{service: serviceMock}
			request := httptest.NewRequest(http.MethodPost, "/customers/2001/account", strings.NewReader(`{"account_type":"saving","amount":5000}`))
			request = mux.SetURLVars(request, map[string]string{"customer_id": "2001"})
			response := httptest.NewRecorder()

			// Act
			handler.NewAccount(response, request)

			// Assert
			if response.Code != appError.Code {
				t.Errorf("status = %d, want %d", response.Code, appError.Code)
			}
			var got string
			if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if got != appError.Message {
				t.Errorf("error message = %q, want %q", got, appError.Message)
			}
		})
	}
}
