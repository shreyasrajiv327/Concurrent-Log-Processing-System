package worker

import (
	"concurrent-log-processing-system/models"
	"fmt"
	"sync"
	"time"
)

func DoWork(id int, jobs <-chan models.Log, results chan<- models.Result, wg *sync.WaitGroup, mu *sync.Mutex, totalProcessed *int, errorCount *int, warningCount *int) {
	defer wg.Done()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for {

		select {
		case job, ok := <-jobs:
			if !ok {
				return
			}
			mu.Lock()

			*totalProcessed++

			if job.Level == "ERROR" {
				*errorCount++
			} else if job.Level == "WARN" {
				*warningCount++
			}

			mu.Unlock()
			results <- models.Result{
				LogID:       job.ID,
				WorkerID:    id,
				Level:       job.Level,
				Success:     true,
				ProcessTime: job.Duration,
			}

		case <-ticker.C:
			fmt.Printf("\nWorker %d is still alive", id)
		}

	}
}
