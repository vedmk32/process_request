package handlers

import (
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"process_request/worker"
)

// RequestHandler handles incoming HTTP requests
type RequestHandler struct {
	Dispatcher *worker.Dispatcher
}

// NewRequestHandler creates a new RequestHandler
func NewRequestHandler(dispatcher *worker.Dispatcher) *RequestHandler {
	return &RequestHandler{
		Dispatcher: dispatcher,
	}
}

// HandleProcessRequest handles the request by queuing it for background processing
func (h *RequestHandler) HandleProcessRequest(c echo.Context) error {
	// Read payload
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Failed to read request body"})
	}

	// Generate a unique Job ID
	jobID := uuid.New().String()

	// Create a job
	job := worker.Job{
		ID:      jobID,
		Payload: body,
	}

	// Important: Try to queue the job. If the queue is full, we should probably
	// reject the request (load shedding) rather than blocking indefinitely,
	// depending on business requirements. The channel operation here will block
	// if the queue is full unless we use a non-blocking select or if we're okay with blocking.
	// We'll just push to the channel for this implementation.
	// A non-blocking version would be:
	/*
		select {
		case h.Dispatcher.JobQueue <- job:
			// Queued successfully
		default:
			// Queue is full (Load Shedding)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "Server is too busy"})
		}
	*/
	
	// Add job to dispatcher queue
	h.Dispatcher.AddJob(job)

	// Immediately return success response (Asynchronous Processing pattern)
	return c.JSON(http.StatusAccepted, map[string]interface{}{
		"status": "accepted",
		"job_id": jobID,
	})
}
