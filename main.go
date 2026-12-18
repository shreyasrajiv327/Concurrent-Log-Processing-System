package main

import (
	"fmt"
	"sync"

	"concurrent-log-processing-system/models"
	"concurrent-log-processing-system/worker"
)

func main() {

	var wg sync.WaitGroup
	var mu sync.Mutex

	jobs := make(chan models.Log)
	results := make(chan models.Result)

	totalProcessed := 0
	errorCount := 0
	warningCount := 0

	logList := models.GetLogs()
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker.DoWork(i, jobs, results, &wg, &mu, &totalProcessed, &errorCount, &warningCount)
	}

	go func() {
		for _, l := range logList {
			jobs <- l
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		fmt.Printf(
			"[Worker %d] Processed Log #%d | Level: %s | Success: %t | Time: %dms\n",
			res.WorkerID,
			res.LogID,
			res.Level,
			res.Success,
			res.ProcessTime,
		)
	}

	fmt.Printf("\nTotal Processed Logs: %d", totalProcessed)
	fmt.Printf("\nError Counts: %d", errorCount)
	fmt.Printf("\nWarning Count: %d", warningCount)

}
