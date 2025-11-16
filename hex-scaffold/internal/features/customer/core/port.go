package core

// CustomerRepository defines the interface for customer data access
type CustomerRepository interface {
	Create(customer *Customer) error
	GetByID(id string) (*Customer, error)
	Update(customer *Customer) error
	Delete(id string) error
	List() ([]*Customer, error)
}