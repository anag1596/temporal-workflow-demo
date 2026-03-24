// starter submits an order workflow to Temporal and waits for the result.
package main

import (
	"context"
	"fmt"
	"log"

	"go.temporal.io/sdk/client"

	act "temporal-demo/activity"
	wf "temporal-demo/workflow"
)

func main() {
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalf("Unable to create Temporal client: %v", err)
	}
	defer c.Close()

	orders := []act.OrderInput{
		{OrderID: "ORD-001", CustomerID: "cust-42", Amount: 99.99},
		{OrderID: "ORD-002", CustomerID: "cust-07", Amount: 249.50},
	}

	for _, order := range orders {
		run, err := c.ExecuteWorkflow(
			context.Background(),
			client.StartWorkflowOptions{
				// WorkflowID makes this idempotent: re-submitting the same ID
				// returns the existing run instead of starting a new one.
				ID:        "order-workflow-" + order.OrderID,
				TaskQueue: wf.TaskQueueName,
			},
			wf.OrderWorkflow,
			order,
		)
		if err != nil {
			log.Fatalf("Failed to start workflow for %s: %v", order.OrderID, err)
		}
		fmt.Printf("Started workflow  workflowID=%s  runID=%s\n", run.GetID(), run.GetRunID())

		var result string
		if err := run.Get(context.Background(), &result); err != nil {
			log.Printf("Workflow %s failed: %v\n", order.OrderID, err)
			continue
		}
		fmt.Printf("Workflow %s result: %s\n\n", order.OrderID, result)
	}
}
