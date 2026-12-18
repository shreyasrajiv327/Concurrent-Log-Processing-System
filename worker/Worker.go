package worker

import (
	"concurrent-log-processing-system/models"
	"sync"
)

func DoWork(id int, jobs <-chan models.Log, results chan<- models.Result, wg *sync.WaitGroup, mu *sync.Mutex, totalProcessed *int, errorCount *int, warningCount *int) {
	defer wg.Done()
	for job := range jobs {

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

	}
}
