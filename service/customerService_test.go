package service

import (
	"testing"

	"github.com/vusimn/banking/domain"
	"github.com/vusimn/banking/errs"
)

type customerRepositoryMock struct {
	customers []domain.Customer
	err       *errs.AppError
	status    string
}

func (r *customerRepositoryMock) FindAll(status string) ([]domain.Customer, *errs.AppError) {
	r.status = status
	return r.customers, r.err
}

func (r *customerRepositoryMock) ById(string) (*domain.Customer, *errs.AppError) {
	return nil, nil
}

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
			repository := &customerRepositoryMock{customers: []domain.Customer{
				{Id: "2000", Name: "Ada", City: "London", Zipcode: "N1", DateofBirth: "1990-01-01", Status: "1"},
				{Id: "2001", Name: "Lin", City: "Paris", Zipcode: "75001", DateofBirth: "1991-02-02", Status: "0"},
			}}
			service := NewCustomerService(repository)

			customers, err := service.GetAllCustomers(test.requestedStatus)

			if err != nil {
				t.Fatalf("GetAllCustomers returned unexpected error: %v", err)
			}
			if repository.status != test.repositoryStatus {
				t.Errorf("repository status = %q, want %q", repository.status, test.repositoryStatus)
			}
			if len(customers) != 2 {
				t.Fatalf("got %d customers, want 2", len(customers))
			}
			if customers[0].Id != "2000" || customers[0].Status != "active" {
				t.Errorf("first customer = %+v, want ID 2000 with active status", customers[0])
			}
			if customers[1].Id != "2001" || customers[1].Status != "inactive" {
				t.Errorf("second customer = %+v, want ID 2001 with inactive status", customers[1])
			}
		})
	}
}

func TestGetAllCustomersPropagatesRepositoryError(t *testing.T) {
	wantErr := errs.NewUnexpectedError("repository failed")
	repository := &customerRepositoryMock{err: wantErr}
	service := NewCustomerService(repository)

	customers, err := service.GetAllCustomers("active")

	if customers != nil {
		t.Errorf("customers = %+v, want nil on error", customers)
	}
	if err != wantErr {
		t.Errorf("error = %v, want original error %v", err, wantErr)
	}
}
