package activity

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// OrderInput is passed to the workflow and threaded through activities.
type OrderInput struct {
	OrderID    string
	CustomerID string
	Amount     float64
}

// ValidateOrder checks the order is well-formed and the customer exists.
func ValidateOrder(ctx context.Context, input OrderInput) (string, error) {
	fmt.Printf("[ValidateOrder] Validating order %s for customer %s\n", input.OrderID, input.CustomerID)

	// Simulate a bad customer check.
	if input.CustomerID == "invalid" {
		return "", errors.New("customer not found")
	}
	if input.Amount <= 0 {
		return "", fmt.Errorf("invalid order amount: %.2f", input.Amount)
	}

	time.Sleep(100 * time.Millisecond) // simulate DB/API call
	return fmt.Sprintf("Order %s validated", input.OrderID), nil
}

// ChargePayment processes the payment for the order.
func ChargePayment(ctx context.Context, input OrderInput) (string, error) {
	fmt.Printf("[ChargePayment] Charging $%.2f for order %s\n", input.Amount, input.OrderID)

	// Simulate a transient payment failure that Temporal will retry.
	if input.OrderID == "flaky-order" {
		return "", errors.New("payment gateway timeout — will retry")
	}

	time.Sleep(200 * time.Millisecond) // simulate payment API
	return fmt.Sprintf("Payment of $%.2f charged for order %s", input.Amount, input.OrderID), nil
}

// ShipOrder creates a shipment record.
func ShipOrder(ctx context.Context, input OrderInput) (string, error) {
	fmt.Printf("[ShipOrder] Creating shipment for order %s\n", input.OrderID)

	time.Sleep(150 * time.Millisecond) // simulate warehouse API
	trackingNumber := fmt.Sprintf("TRACK-%s-001", input.OrderID)
	return fmt.Sprintf("Order %s shipped — tracking: %s", input.OrderID, trackingNumber), nil
}

// SendConfirmation emails the customer.
func SendConfirmation(ctx context.Context, input OrderInput, trackingInfo string) error {
	fmt.Printf("[SendConfirmation] Emailing customer %s: %s\n", input.CustomerID, trackingInfo)
	time.Sleep(50 * time.Millisecond)
	return nil
}
