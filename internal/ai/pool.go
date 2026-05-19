package ai

import (
	"context"
	"sync"
)

type Job struct {
	FileID   int
	CodeBody string
}

type Result struct {
	FileID         int
	RefactoredCode string
	Err            error
}

type WorkerPool struct {
	client     *AIClient
	numWorkers int
}

func NewWorkerPool(client *AIClient, workers int) *WorkerPool {
	return &WorkerPool{client: client, numWorkers: workers}
}

func (wp *WorkerPool) Run(ctx context.Context, jobs []Job) []Result {
	jobsChan := make(chan Job, len(jobs))
	resultsChan := make(chan Result, len(jobs))
	var wg sync.WaitGroup

	// Запуск фіксованої кількості горутин-воркерів
	for w := 1; w <= wp.numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobsChan {
				resCode, err := wp.client.AnalyzeCodeWithRetry(ctx, job.CodeBody)
				resultsChan <- Result{FileID: job.FileID, RefactoredCode: resCode, Err: err}
			}
		}()
	}

	// Передача завдань у вхідний канал
	for _, job := range jobs {
		jobsChan <- job
	}
	close(jobsChan)

	// Блокування до завершення обробки всіх горутин
	wg.Wait()
	close(resultsChan)

	var results []Result
	for res := range resultsChan {
		results = append(results, res)
	}
	return results
}
