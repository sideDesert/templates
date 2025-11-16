package core

import "context"

// CustomerService handles business logic for customer entities
type CustomerService struct {
	repo CustomerRepository
}

// NewCustomerService creates a new CustomerService
func NewCustomerService(repo CustomerRepository) *CustomerService {
	return &CustomerService{
		repo: repo,
	}
}

// Create creates a new customer
func (s *customerService) Create(ctx context.Context, Customer *customer) error {
	return s.repo.Create(customer)
}

// GetByID retrieves a customer by ID
func (s *customerService) GetByID(ctx context.Context, id string) (*Customer, error) {
	return s.repo.GetByID(id)
}

// Update updates a customer
func (s *customerService) Update(ctx context.Context, customer *customer) error {
	return s.repo.Update(Customer)
}

// Delete deletes a customer by ID
func (s *customerService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(id)
}

// List retrieves all customer entities
func (s *CustomerService) List(ctx context.Context) ([]*Customer, error) {
	return s.repo.List()
}