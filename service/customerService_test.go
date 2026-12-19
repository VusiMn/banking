package service

import (
	"testing"

	"github.com/vusimn/banking/domain"
	"github.com/vusimn/banking-lib/errs"
	domainMocks "github.com/vusimn/banking/mocks/domain"
	"go.uber.org/mock/gomock"
)

func TestGetAllCustomersMapsStatusAndReturnsDTOs(t *testing.T) {
	tests := []struct {
		name             string
		requestedStatus  string
		repositoryStatus string
	}{
		{name: "active", requestedStatus: "active", repositoryStatus: "1"},
		{name: "inactive", requestedStatus: "inactive", repositoryStatus: "0"},
		{name: "all for empty status", requestedStatus: "", repositoryStatus: ""},
		{name: "all for unknown status", requestedStatus: "pending", repositoryStatus: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Arrange
			ctrl := gomock.NewController(t)
			repository := domainMocks.NewMockCustomerRepository(ctrl)
			repository.EXPECT().FindAll(test.repositoryStatus).Return([]domain.Customer{
				{Id: "2000", Name: "Ada", City: "London", Zipcode: "N1", DateofBirth: "1990-01-01", Status: "1"},
				{Id: "2001", Name: "Lin", City: "Paris", Zipcode: "75001", DateofBirth: "1991-02-02", Status: "0"},
			}, nil).Times(1)
			service := NewCustomerService(repository)

			// Act
			customers, err := service.GetAllCustomers(test.requestedStatus)

			// Assert
			if err != nil {
				t.Fatalf("GetAllCustomers returned unexpected error: %v", err)
			}
			if len(customers) != 2 {
				t.Fatalf("got %d customers, want 2", len(customers))
			}
			if customers[0].Id != "2000" || customers[0].Name != "Ada" || customers[0].City != "London" || customers[0].Zipcode != "N1" || customers[0].DateofBirth != "1990-01-01" || customers[0].Status != "active" {
				t.Errorf("first customer = %+v, want Ada's active customer details", customers[0])
			}
			if customers[1].Id != "2001" || customers[1].Name != "Lin" || customers[1].City != "Paris" || customers[1].Zipcode != "75001" || customers[1].DateofBirth != "1991-02-02" || customers[1].Status != "inactive" {
				t.Errorf("second customer = %+v, want Lin's inactive customer details", customers[1])
			}
		})
	}
}

func TestGetAllCustomersPropagatesRepositoryError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	wantErr := errs.NewUnexpectedError("repository failed")
	repository := domainMocks.NewMockCustomerRepository(ctrl)
	repository.EXPECT().FindAll("1").Return(nil, wantErr).Times(1)
	service := NewCustomerService(repository)

	// Act
	customers, err := service.GetAllCustomers("active")

	// Assert
	if customers != nil {
		t.Errorf("customers = %+v, want nil on error", customers)
	}
	if err != wantErr {
		t.Errorf("error = %v, want original error %v", err, wantErr)
	}
}

func TestGetCustomerMapsRepositoryCustomerToDTO(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repository := domainMocks.NewMockCustomerRepository(ctrl)
	repository.EXPECT().ById("2001").Return(&domain.Customer{
		Id:          "2001",
		Name:        "Lin",
		City:        "Paris",
		Zipcode:     "75001",
		DateofBirth: "1991-02-02",
		Status:      "0",
	}, nil).Times(1)
	service := NewCustomerService(repository)

	// Act
	customer, err := service.GetCustomer("2001")

	// Assert
	if err != nil {
		t.Fatalf("GetCustomer returned unexpected error: %v", err)
	}
	want := domain.Customer{Id: "2001", Name: "Lin", City: "Paris", Zipcode: "75001", DateofBirth: "1991-02-02", Status: "0"}.ToDto()
	if customer == nil || *customer != want {
		t.Errorf("customer = %+v, want %+v", customer, want)
	}
}

func TestGetCustomerPropagatesRepositoryError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	wantErr := errs.NewUnexpectedError("customer lookup failed")
	repository := domainMocks.NewMockCustomerRepository(ctrl)
	repository.EXPECT().ById("2001").Return(nil, wantErr).Times(1)
	service := NewCustomerService(repository)

	// Act
	customer, err := service.GetCustomer("2001")

	// Assert
	if customer != nil {
		t.Errorf("customer = %+v, want nil on error", customer)
	}
	if err != wantErr {
		t.Errorf("error = %v, want original error %v", err, wantErr)
	}
}
