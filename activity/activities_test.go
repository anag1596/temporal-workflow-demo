package activity_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"

	"temporal-demo/activity"
)

// activityEnv wraps Temporal's test activity environment so activity functions
// are called with a proper context (includes heartbeat support, etc.).
func newEnv(t *testing.T) *testsuite.TestActivityEnvironment {
	t.Helper()
	var ts testsuite.WorkflowTestSuite
	env := ts.NewTestActivityEnvironment()
	env.RegisterActivity(activity.ValidateOrder)
	env.RegisterActivity(activity.ChargePayment)
	env.RegisterActivity(activity.ShipOrder)
	env.RegisterActivity(activity.SendConfirmation)
	return env
}

func TestValidateOrder_Valid(t *testing.T) {
	env := newEnv(t)
	input := activity.OrderInput{OrderID: "O1", CustomerID: "cust-1", Amount: 50.0}

	val, err := env.ExecuteActivity(activity.ValidateOrder, input)
	require.NoError(t, err)

	var result string
	require.NoError(t, val.Get(&result))
	assert.Contains(t, result, "O1 validated")
}

func TestValidateOrder_InvalidCustomer(t *testing.T) {
	env := newEnv(t)
	input := activity.OrderInput{OrderID: "O2", CustomerID: "invalid", Amount: 10.0}

	_, err := env.ExecuteActivity(activity.ValidateOrder, input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "customer not found")
}

func TestValidateOrder_ZeroAmount(t *testing.T) {
	env := newEnv(t)
	input := activity.OrderInput{OrderID: "O3", CustomerID: "cust-1", Amount: 0}

	_, err := env.ExecuteActivity(activity.ValidateOrder, input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid order amount")
}

func TestChargePayment_Success(t *testing.T) {
	env := newEnv(t)
	input := activity.OrderInput{OrderID: "O4", CustomerID: "cust-2", Amount: 120.0}

	val, err := env.ExecuteActivity(activity.ChargePayment, input)
	require.NoError(t, err)

	var result string
	require.NoError(t, val.Get(&result))
	assert.Contains(t, result, "120.00")
}

func TestChargePayment_FlakyOrder(t *testing.T) {
	env := newEnv(t)
	// In real Temporal this would be retried; the activity itself always errors on "flaky-order".
	input := activity.OrderInput{OrderID: "flaky-order", CustomerID: "cust-3", Amount: 9.99}

	_, err := env.ExecuteActivity(activity.ChargePayment, input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "payment gateway timeout")
}

func TestShipOrder(t *testing.T) {
	env := newEnv(t)
	input := activity.OrderInput{OrderID: "O5", CustomerID: "cust-4", Amount: 30.0}

	val, err := env.ExecuteActivity(activity.ShipOrder, input)
	require.NoError(t, err)

	var result string
	require.NoError(t, val.Get(&result))
	assert.Contains(t, result, "TRACK-O5-001")
}

func TestSendConfirmation(t *testing.T) {
	env := newEnv(t)
	input := activity.OrderInput{OrderID: "O6", CustomerID: "cust-5", Amount: 20.0}

	_, err := env.ExecuteActivity(activity.SendConfirmation, input, "Order shipped!")
	assert.NoError(t, err)
}

// Direct unit test — no Temporal environment needed.
func TestValidateOrder_Direct(t *testing.T) {
	input := activity.OrderInput{OrderID: "O7", CustomerID: "cust-6", Amount: 5.0}
	result, err := activity.ValidateOrder(context.Background(), input)
	require.NoError(t, err)
	assert.Contains(t, result, "O7")
}
