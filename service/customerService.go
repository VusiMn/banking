package service

import (
	"github.com/vusimn/banking/domain"
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking-lib/errs"
)

// CustomerService interface is the signiture method invokeable by public
//
//go:generate mockgen -destination=../mocks/service/mockCustomerService.go -package=service github.com/vusimn/banking/service CustomerService
type CustomerService interface {
	GetAllCustomers(string) ([]dto.CustomerResponse, *errs.AppError)
	GetCustomer(string) (*dto.CustomerResponse, *errs.AppError)
}

// DefaultCustomerService connecting this to Hexagonal architecture we see customer has a dependency to the server side so have repo interface
// struct is similar to a case class
type DefaultCustomerService struct {
	repo domain.CustomerRepository
}

// write reciever function for this attach it to customer service this is like implementation of the interface
func (s DefaultCustomerService) GetAllCustomers(status string) ([]dto.CustomerResponse, *errs.AppError) {
	repositoryStatus := ""
	switch status {
	case "active":
		repositoryStatus = "1"
	case "inactive":
		repositoryStatus = "0"
	}

	customers, err := s.repo.FindAll(repositoryStatus)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.CustomerResponse, 0, len(customers))
	for _, customer := range customers {
		responses = append(responses, customer.ToDto())
	}

	return responses, nil

}

func (s DefaultCustomerService) GetCustomer(id string) (*dto.CustomerResponse, *errs.AppError) {
	c, err := s.repo.ById(id)
	if err != nil {
		return nil, err
	}
	response := c.ToDto()

	return &response, nil
}

//Implement helper function that would instantiate this default helper service

func NewCustomerService(repository domain.CustomerRepository) DefaultCustomerService {
	return DefaultCustomerService{repository}
}
