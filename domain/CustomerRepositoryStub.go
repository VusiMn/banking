package domain

// CustomerRepositoryStub This is same as saying we have a class called CustomerRepositoryStub it have function associated to it e.g. FindAll
//It get instatiated by the new  NewCustomerRepositoryStub which provide it inputs values
type CustomerRepositoryStub struct {
	customers []Customer
}

func (s CustomerRepositoryStub) FindAll() ([]Customer, error) {
	return s.customers, nil
}

func NewCustomerRepositoryStub() CustomerRepositoryStub {
	customers := []Customer{
		{"1001", "Ashish", "New Delhi", "110011", "2000-01-01", "1"},
		{"1002", "Rob", "New Delhi", "110011", "2000-01-01", "1"},
	}
	return CustomerRepositoryStub{customers: customers}
}
