package core

// Customer represents the customer domain entity
type Customer struct {
	ID   string `json:"id"`
	// Add your fields here
}

// NewCustomer creates a new Customer instance
func NewCustomer() *Customer {
	return &Customer{
		ID: generateID(),
	}
}

// generateID generates a unique ID (replace with actual implementation)
func generateID() string {
	return "placeholder-id"
}