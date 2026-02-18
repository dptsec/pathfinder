package pathfinder

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"golang.org/x/time/rate"
)

type Job struct {
	Config       *Config
	Mutex        sync.Mutex
	Rate         *rate.Limiter
	Runner       *Runner
	ErrorCounter int
	Attempts     int
	Total        int
	Running      bool
	queue        []QueueJob
	seen         map[string]struct{}
}

type QueueJob struct {
	URL     string
	Payload string
}

func NewJob(config *Config) *Job {
	var job Job

	if config.Rate <= 0 {
		job.Rate = rate.NewLimiter(rate.Inf, 0)
	} else {
		job.Rate = rate.NewLimiter(rate.Limit(config.Rate), config.Rate)
	}
	job.Running = true
	job.Config = config
	job.Attempts = 0
	job.Total = 0
	job.ErrorCounter = 0
	job.queue = make([]QueueJob, 0)
	job.seen = make(map[string]struct{})

	return &job
}

func (job *Job) RateLimit(ctx context.Context, task QueueJob) error {
	if job.checkError() {
		return errors.New("Hit maximum error rate")
	}

	if err := job.Rate.Wait(ctx); err != nil {
		return err
	}

	job.addAttempt()
	resp, err := job.Runner.Fetch(task.URL, task.Payload)
	if err != nil {
		job.addError()
		return err
	}

	if resp.StatusCode >= http.StatusBadRequest {
		job.addError()
	}

	resp.Compare()
	return nil
}

func (job *Job) Start() error {
	var wg sync.WaitGroup

	fmt.Printf("[*] Running %d total queued jobs\n", job.Total)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runner, err := NewRunner(job.Config)
	if err != nil {
		return err
	}
	job.Runner = runner
	defer job.Runner.Close()
	threads := make(chan QueueJob, job.Config.Threads)

	for i := 0; i < job.Config.Threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range threads {
				select {
				case <-ctx.Done():
					return
				default:
					if err := job.RateLimit(ctx, task); err != nil {
						// Avoid spamming context errors with all the threads
						if err != context.Canceled {
							fmt.Printf("[-] Error: %v\n", err)
						}
						job.stop(cancel)
						return
					}
				}
			}
		}()
	}

	for _, tasks := range job.queue {
		if !job.Running {
			break
		}

		threads <- tasks
	}

	close(threads)
	wg.Wait()
	hits := 0
	if job.Runner != nil {
		hits = job.Runner.HitCount()
	}
	fmt.Printf("[*] Completed %d attempts (%d errors) - Findings: %d\n", job.Attempts, job.ErrorCounter, hits)
	return nil
}

func (job *Job) Queue(URL string, payload string) {
	var queue QueueJob
	if _, exists := job.seen[URL]; exists {
		return
	}

	queue.URL = URL
	queue.Payload = payload
	job.queue = append(job.queue, queue)
	job.Total++
	job.seen[URL] = struct{}{}
}

func (job *Job) checkError() bool {
	job.Mutex.Lock()
	defer job.Mutex.Unlock()
	if job.Attempts > 50 && job.Config.StopError {
		if (float64(job.ErrorCounter) / float64(job.Attempts)) > 0.75 {
			return true
		}
	}
	return false
}

func (job *Job) stop(cancel context.CancelFunc) {
	job.Mutex.Lock()
	defer job.Mutex.Unlock()
	job.Running = false
	cancel()
}

func (job *Job) addAttempt() {
	job.Mutex.Lock()
	defer job.Mutex.Unlock()
	job.Attempts++
}

func (job *Job) addError() {
	job.Mutex.Lock()
	defer job.Mutex.Unlock()
	job.ErrorCounter++
}
