package workflow

import (
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	act "temporal-demo/activity"
)

// TaskQueueName is shared between the worker and the starter.
const TaskQueueName = "order-processing"

// OrderWorkflow orchestrates the full order lifecycle.
//
// Key Temporal concepts demonstrated here:
//   - Sequential activity execution with typed results
//   - Per-activity retry policies
//   - Activity timeouts
//   - Workflow-level error propagation
func OrderWorkflow(ctx workflow.Context, input act.OrderInput) (string, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("OrderWorkflow started", "orderID", input.OrderID)

	// Default activity options applied to all activities unless overridden.
	baseOpts := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts:    3,
			InitialInterval:    time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    30 * time.Second,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, baseOpts)

	// --- Step 1: Validate ---
	var validationResult string
	if err := workflow.ExecuteActivity(ctx, act.ValidateOrder, input).Get(ctx, &validationResult); err != nil {
		return "", temporal.NewApplicationError("validation failed", "ValidationError", err)
	}
	logger.Info("Validation complete", "result", validationResult)

	// --- Step 2: Charge payment (uses a longer timeout) ---
	paymentCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts:    5,
			InitialInterval:    2 * time.Second,
			BackoffCoefficient: 1.5,
		},
	})
	var paymentResult string
	if err := workflow.ExecuteActivity(paymentCtx, act.ChargePayment, input).Get(ctx, &paymentResult); err != nil {
		return "", temporal.NewApplicationError("payment failed", "PaymentError", err)
	}
	logger.Info("Payment complete", "result", paymentResult)

	// --- Step 3: Ship ---
	var shipResult string
	if err := workflow.ExecuteActivity(ctx, act.ShipOrder, input).Get(ctx, &shipResult); err != nil {
		return "", temporal.NewApplicationError("shipping failed", "ShippingError", err)
	}
	logger.Info("Shipping complete", "result", shipResult)

	// --- Step 4: Send confirmation (fire-and-forget style — we don't fail the
	//     workflow if the email bounces, so we log but ignore the error) ---
	_ = workflow.ExecuteActivity(ctx, act.SendConfirmation, input, shipResult).Get(ctx, nil)

	summary := "Order " + input.OrderID + " successfully processed — " + shipResult
	logger.Info("OrderWorkflow completed", "summary", summary)
	return summary, nil
}

// RegisterActivities returns the list of activity functions to be registered
// on the worker. Centralising this avoids import cycles in the worker package.
func ActivityList() []interface{} {
	return []interface{}{
		act.ValidateOrder,
		act.ChargePayment,
		act.ShipOrder,
		act.SendConfirmation,
	}
}

// ActivityOptions returns the default options used when registering activities.
func DefaultActivityOptions() activity.RegisterOptions {
	return activity.RegisterOptions{}
}
