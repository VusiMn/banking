package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gorilla/mux"
	"github.com/vusimn/banking-lib/errs"
	"github.com/vusimn/banking/dto"
	serviceMocks "github.com/vusimn/banking/mocks/service"
	"go.uber.org/mock/gomock"
)

func Test_should_return_customer_with_status_code_200(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mockService := serviceMocks.NewMockCustomerService(ctrl)
	dummyCustomers := []dto.CustomerResponse{{
		Id:          "2001",
		Name:        "Jane Doe",
		City:        "London",
		Zipcode:     "SW1A 1AA",
		DateofBirth: "1990-01-01",
		Status:      "active",
	}}
	mockService.EXPECT().GetAllCustomers("").Return(dummyCustomers, nil).Times(1)

	handler := CustomerHandlers{service: mockService}
	router := mux.NewRouter()
	router.HandleFunc("/customers", handler.getAllCustomers).Methods(http.MethodGet)

	request := httptest.NewRequest(http.MethodGet, "/customers", nil)
	response := httptest.NewRecorder()
	// Act
	router.ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", response.Code, http.StatusOK)
	}

	var got []dto.CustomerResponse
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if !reflect.DeepEqual(got, dummyCustomers) {
		t.Errorf("response customers = %#v, want %#v", got, dummyCustomers)
	}
}

func Test_should_return_customers_filtered_by_status(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mockService := serviceMocks.NewMockCustomerService(ctrl)
	dummyCustomers := []dto.CustomerResponse{{Id: "2001", Name: "Jane Doe", Status: "active"}}
	mockService.EXPECT().GetAllCustomers("active").Return(dummyCustomers, nil).Times(1)

	handler := CustomerHandlers{service: mockService}
	router := mux.NewRouter()
	router.HandleFunc("/customers", handler.getAllCustomers).Methods(http.MethodGet)

	request := httptest.NewRequest(http.MethodGet, "/customers?status=active", nil)
	response := httptest.NewRecorder()
	// Act
	router.ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", response.Code, http.StatusOK)
	}

	var got []dto.CustomerResponse
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if !reflect.DeepEqual(got, dummyCustomers) {
		t.Errorf("response customers = %#v, want %#v", got, dummyCustomers)
	}
}

func Test_should_return_error_when_get_all_customers_fails(t *testing.T) {
	for _, test := range []struct {
		name string
		err  *errs.AppError
	}{
		{name: "bad request", err: errs.NewBadRequestError("invalid status")},
		{name: "unexpected error", err: errs.NewUnexpectedError("could not retrieve customers")},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Arrange
			ctrl := gomock.NewController(t)
			mockService := serviceMocks.NewMockCustomerService(ctrl)
			mockService.EXPECT().GetAllCustomers("").Return([]dto.CustomerResponse(nil), test.err).Times(1)

			handler := CustomerHandlers{service: mockService}
			router := mux.NewRouter()
			router.HandleFunc("/customers", handler.getAllCustomers).Methods(http.MethodGet)

			request := httptest.NewRequest(http.MethodGet, "/customers", nil)
			response := httptest.NewRecorder()
			// Act
			router.ServeHTTP(response, request)

			// Assert
			assertCustomerHandlerError(t, response, test.err)
		})
	}
}

func Test_should_return_customer_with_status_code_200_when_customer_exists(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	mockService := serviceMocks.NewMockCustomerService(ctrl)
	dummyCustomer := &dto.CustomerResponse{
		Id:          "2001",
		Name:        "Jane Doe",
		City:        "London",
		Zipcode:     "SW1A 1AA",
		DateofBirth: "1990-01-01",
		Status:      "active",
	}
	mockService.EXPECT().GetCustomer("2001").Return(dummyCustomer, nil).Times(1)

	handler := CustomerHandlers{service: mockService}
	router := mux.NewRouter()
	router.HandleFunc("/customers/{customer_id}", handler.getCustomer).Methods(http.MethodGet)

	request := httptest.NewRequest(http.MethodGet, "/customers/2001", nil)
	response := httptest.NewRecorder()
	// Act
	router.ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", response.Code, http.StatusOK)
	}

	var got dto.CustomerResponse
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if !reflect.DeepEqual(got, *dummyCustomer) {
		t.Errorf("response customer = %#v, want %#v", got, *dummyCustomer)
	}
}

func Test_should_return_error_when_get_customer_fails(t *testing.T) {
	for _, test := range []struct {
		name string
		err  *errs.AppError
	}{
		{name: "customer not found", err: errs.NewNotFoundError("customer not found")},
		{name: "unexpected error", err: errs.NewUnexpectedError("could not retrieve customer")},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Arrange
			ctrl := gomock.NewController(t)
			mockService := serviceMocks.NewMockCustomerService(ctrl)
			mockService.EXPECT().GetCustomer("2001").Return((*dto.CustomerResponse)(nil), test.err).Times(1)

			handler := CustomerHandlers{service: mockService}
			router := mux.NewRouter()
			router.HandleFunc("/customers/{customer_id}", handler.getCustomer).Methods(http.MethodGet)

			request := httptest.NewRequest(http.MethodGet, "/customers/2001", nil)
			response := httptest.NewRecorder()
			// Act
			router.ServeHTTP(response, request)

			// Assert
			assertCustomerHandlerError(t, response, test.err)
		})
	}
}

func assertCustomerHandlerError(t *testing.T, response *httptest.ResponseRecorder, appError *errs.AppError) {
	t.Helper()
	if response.Code != appError.Code {
		t.Errorf("status code = %d, want %d", response.Code, appError.Code)
	}

	var got errs.AppError
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode error response body: %v", err)
	}
	if got.Message != appError.Message {
		t.Errorf("error message = %q, want %q", got.Message, appError.Message)
	}
}
