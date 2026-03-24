// worker is the long-running process that polls Temporal for tasks and
// executes workflow and activity logic.
package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	act "temporal-demo/activity"
	wf "temporal-demo/workflow"
)

func main() {
	// Connect to the local Temporal server (default: localhost:7233).
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalf("Unable to create Temporal client: %v", err)
	}
	defer c.Close()

	// Create a worker bound to the task queue.
	// All activities and workflows registered here will be executed by this worker.
	w := worker.New(c, wf.TaskQueueName, worker.Options{})

	// Register the workflow function.
	w.RegisterWorkflow(wf.OrderWorkflow)

	// Register all activity functions.
	for _, a := range wf.ActivityList() {
		w.RegisterActivity(a)
	}

	// Suppress the "no registered activities" warning when only testing.
	_ = act.OrderInput{}

	log.Printf("Worker listening on task queue: %s", wf.TaskQueueName)
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalf("Worker error: %v", err)
	}
}
