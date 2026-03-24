package workflow_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"go.temporal.io/sdk/testsuite"

	act "temporal-demo/activity"
	wf "temporal-demo/workflow"
)

// WorkflowTestSuite groups all workflow tests. Embedding testsuite.WorkflowTestSuite
// gives us a test environment that simulates Temporal without a live server.
type WorkflowTestSuite struct {
	suite.Suite
	testsuite.WorkflowTestSuite
	env *testsuite.TestWorkflowEnvironment
}

func (s *WorkflowTestSuite) SetupTest() {
	s.env = s.NewTestWorkflowEnvironment()
}

func (s *WorkflowTestSuite) AfterTest(_, _ string) {
	s.env.AssertExpectations(s.T())
}

// --- Happy path ---

func (s *WorkflowTestSuite) Test_HappyPath() {
	input := act.OrderInput{OrderID: "ORD-001", CustomerID: "cust-42", Amount: 99.99}

	// Mock each activity so the test is fast and deterministic.
	s.env.OnActivity(act.ValidateOrder, mock.Anything, input).
		Return("Order ORD-001 validated", nil)

	s.env.OnActivity(act.ChargePayment, mock.Anything, input).
		Return("Payment of $99.99 charged for order ORD-001", nil)

	s.env.OnActivity(act.ShipOrder, mock.Anything, input).
		Return("Order ORD-001 shipped — tracking: TRACK-ORD-001-001", nil)

	s.env.OnActivity(act.SendConfirmation, mock.Anything, input, mock.AnythingOfType("string")).
		Return(nil)

	s.env.ExecuteWorkflow(wf.OrderWorkflow, input)

	s.True(s.env.IsWorkflowCompleted())
	s.NoError(s.env.GetWorkflowError())

	var result string
	s.NoError(s.env.GetWorkflowResult(&result))
	s.Contains(result, "ORD-001")
	s.Contains(result, "successfully processed")
}

// --- Validation failure ---

func (s *WorkflowTestSuite) Test_ValidationFailure() {
	input := act.OrderInput{OrderID: "ORD-BAD", CustomerID: "invalid", Amount: 50.0}

	s.env.OnActivity(act.ValidateOrder, mock.Anything, input).
		Return("", errors.New("customer not found"))

	s.env.ExecuteWorkflow(wf.OrderWorkflow, input)

	s.True(s.env.IsWorkflowCompleted())
	s.Error(s.env.GetWorkflowError())

	// Payment and shipping must NOT be called.
	s.env.AssertNotCalled(s.T(), "ChargePayment")
	s.env.AssertNotCalled(s.T(), "ShipOrder")
}

// --- Payment failure (retries exhausted) ---

func (s *WorkflowTestSuite) Test_PaymentFailure() {
	input := act.OrderInput{OrderID: "ORD-PAY", CustomerID: "cust-1", Amount: 10.0}

	s.env.OnActivity(act.ValidateOrder, mock.Anything, input).
		Return("Order ORD-PAY validated", nil)

	// Simulate all retries failing.
	s.env.OnActivity(act.ChargePayment, mock.Anything, input).
		Return("", errors.New("payment gateway down"))

	s.env.ExecuteWorkflow(wf.OrderWorkflow, input)

	s.True(s.env.IsWorkflowCompleted())
	s.Error(s.env.GetWorkflowError())
	s.env.AssertNotCalled(s.T(), "ShipOrder")
}

// --- Zero amount order ---

func (s *WorkflowTestSuite) Test_InvalidAmount() {
	input := act.OrderInput{OrderID: "ORD-ZERO", CustomerID: "cust-1", Amount: 0}

	s.env.OnActivity(act.ValidateOrder, mock.Anything, input).
		Return("", errors.New("invalid order amount: 0.00"))

	s.env.ExecuteWorkflow(wf.OrderWorkflow, input)

	s.True(s.env.IsWorkflowCompleted())
	s.Error(s.env.GetWorkflowError())
}

// --- Email failure is tolerated ---

func (s *WorkflowTestSuite) Test_ConfirmationEmailFailureIsIgnored() {
	input := act.OrderInput{OrderID: "ORD-EMAIL", CustomerID: "cust-5", Amount: 75.0}

	s.env.OnActivity(act.ValidateOrder, mock.Anything, input).
		Return("Order ORD-EMAIL validated", nil)
	s.env.OnActivity(act.ChargePayment, mock.Anything, input).
		Return("Payment of $75.00 charged for order ORD-EMAIL", nil)
	s.env.OnActivity(act.ShipOrder, mock.Anything, input).
		Return("Order ORD-EMAIL shipped — tracking: TRACK-ORD-EMAIL-001", nil)

	// Email fails but the workflow should still succeed.
	s.env.OnActivity(act.SendConfirmation, mock.Anything, input, mock.AnythingOfType("string")).
		Return(errors.New("SMTP error"))

	s.env.ExecuteWorkflow(wf.OrderWorkflow, input)

	s.True(s.env.IsWorkflowCompleted())
	s.NoError(s.env.GetWorkflowError()) // workflow still succeeds

	var result string
	s.NoError(s.env.GetWorkflowResult(&result))
	s.Contains(result, "successfully processed")
}

// Run the suite.
func TestOrderWorkflow(t *testing.T) {
	suite.Run(t, new(WorkflowTestSuite))
}
