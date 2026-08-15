package worker

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"process_request/config"
)

// Job represents a single unit of work to be processed
type Job struct {
	ID      string
	Payload []byte
}

// Dispatcher manages the worker pool and job queue
type Dispatcher struct {
	WorkerPool chan chan Job
	JobQueue   chan Job
	saveQueue  chan Job
	maxWorkers int
	workers    []*Worker
	wg         sync.WaitGroup
	quit       chan bool
}

// Worker represents the worker that executes the job
type Worker struct {
	WorkerPool chan chan Job
	JobChannel chan Job
	saveQueue  chan Job
	quit       chan bool
}

// NewDispatcher creates a new dispatcher with a specific number of workers and max queue size
func NewDispatcher(maxWorkers int, maxQueueSize int) *Dispatcher {
	pool := make(chan chan Job, maxWorkers)
	queue := make(chan Job, maxQueueSize)
	saveQueue := make(chan Job, maxQueueSize)
	return &Dispatcher{
		WorkerPool: pool,
		JobQueue:   queue,
		saveQueue:  saveQueue,
		maxWorkers: maxWorkers,
		quit:       make(chan bool),
	}
}

// Run starts the dispatcher and all workers
func (d *Dispatcher) Run() {
	// Starting n number of workers
	for i := 0; i < d.maxWorkers; i++ {
		worker := NewWorker(d.WorkerPool, d.saveQueue)
		d.workers = append(d.workers, worker)
		worker.Start(&d.wg)
	}

	d.wg.Add(1)
	go d.batchSaver()

	go d.dispatch()
}

// dispatch listens for incoming jobs and dispatches them to available workers
func (d *Dispatcher) dispatch() {
	for {
		select {
		case job := <-d.JobQueue:
			// A job request has been received
			go func(job Job) {
				// Try to obtain a worker job channel that is available.
				// This will block until a worker is idle
				jobChannel := <-d.WorkerPool

				// Dispatch the job to the worker job channel
				jobChannel <- job
			}(job)
		case <-d.quit:
			return
		}
	}
}

// Stop stops the dispatcher and all workers gracefully
func (d *Dispatcher) Stop() {
	close(d.quit)
	for _, worker := range d.workers {
		worker.Stop()
	}
	d.wg.Wait()
	log.Println("All workers stopped gracefully.")
}

// AddJob adds a job to the queue.
func (d *Dispatcher) AddJob(job Job) {
	d.JobQueue <- job
}

// NewWorker creates a new worker
func NewWorker(workerPool chan chan Job, saveQueue chan Job) *Worker {
	return &Worker{
		WorkerPool: workerPool,
		JobChannel: make(chan Job),
		saveQueue:  saveQueue,
		quit:       make(chan bool),
	}
}

// Start starts the worker listening for jobs
func (w *Worker) Start(wg *sync.WaitGroup) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			// Register the current worker into the worker queue.
			w.WorkerPool <- w.JobChannel

			select {
			case job := <-w.JobChannel:
				// We have received a work request.
				w.processJob(job)

			case <-w.quit:
				// We have received a signal to stop
				return
			}
		}
	}()
}

// processJob simulates the actual work being done
func (w *Worker) processJob(job Job) {
	log.Printf("Worker started job: %s\n", job.ID)

	// Simulate work (e.g., database operation, calling external API, etc.)
	time.Sleep(100 * time.Millisecond)

	// Send to saveQueue for batching
	w.saveQueue <- job

	log.Printf("Worker finished job: %s\n", job.ID)
}

// Stop signals the worker to stop listening for work requests.
func (w *Worker) Stop() {
	go func() {
		w.quit <- true
	}()
}

// batchSaver reads from saveQueue and inserts in batches
func (d *Dispatcher) batchSaver() {
	defer d.wg.Done()

	batchSize := config.AppConfig.BatchSize
	batch := make([]Job, 0, batchSize)
	ticker := time.NewTicker(config.AppConfig.BatchTimeoutMs)
	defer ticker.Stop()

	for {
		select {
		case job := <-d.saveQueue:
			batch = append(batch, job)
			if len(batch) >= batchSize {
				d.flushBatch(batch)
				batch = make([]Job, 0, batchSize) // reset batch
			}
		case <-ticker.C:
			if len(batch) > 0 {
				d.flushBatch(batch)
				batch = make([]Job, 0, batchSize)
			}
		case <-d.quit:
			// Flush remaining before quitting
			if len(batch) > 0 {
				d.flushBatch(batch)
			}
			return
		}
	}
}

// flushBatch inserts a batch of jobs into the database
func (d *Dispatcher) flushBatch(batch []Job) {
	if config.DB == nil {
		return
	}

	valueStrings := make([]string, 0, len(batch))
	valueArgs := make([]interface{}, 0, len(batch)*3)

	for i, job := range batch {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d)", i*3+1, i*3+2, i*3+3))
		valueArgs = append(valueArgs, job.ID, job.Payload, "processed")
	}

	stmt := fmt.Sprintf("INSERT INTO requests (id, payload, status) VALUES %s", strings.Join(valueStrings, ","))

	_, err := config.DB.Exec(stmt, valueArgs...)
	if err != nil {
		log.Printf("BatchSaver failed to insert batch of %d jobs: %v\n", len(batch), err)
	} else {
		log.Printf("BatchSaver successfully saved batch of %d jobs\n", len(batch))
	}
}
