package pipefy

import (
	"sync"
	"time"

	"github.com/catalise/fidc-pipefy/internal/cvm"
)

// CardJob representa um trabalho de criação de card.
type CardJob struct {
	Fundo cvm.Fundo
	Index int
	Total int
}

// CardResult representa o resultado de uma criação de card.
type CardResult struct {
	Fundo    cvm.Fundo
	Success  bool
	CardID   string
	Error    error
	Duration time.Duration
	WorkerID int
}

// CreateCardsParallel cria cards em paralelo usando um pool de workers.
func (c *Client) CreateCardsParallel(fundos []cvm.Fundo, numWorkers int) []CardResult {
	if numWorkers < 1 {
		numWorkers = 1
	}
	if numWorkers > len(fundos) {
		numWorkers = len(fundos)
	}

	jobs := make(chan CardJob, len(fundos))
	results := make(chan CardResult, len(fundos))

	// Spawn workers
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go c.worker(i+1, jobs, results, &wg)
	}

	// Enqueue jobs
	for i, fundo := range fundos {
		jobs <- CardJob{
			Fundo: fundo,
			Index: i + 1,
			Total: len(fundos),
		}
	}
	close(jobs)

	// Wait for workers to finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	allResults := make([]CardResult, 0, len(fundos))
	for result := range results {
		allResults = append(allResults, result)
	}

	return allResults
}

// worker processa jobs do canal e envia resultados.
func (c *Client) worker(id int, jobs <-chan CardJob, results chan<- CardResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		start := time.Now()

		cardID, err := c.CreateCard(job.Fundo)

		results <- CardResult{
			Fundo:    job.Fundo,
			Success:  err == nil,
			CardID:   cardID,
			Error:    err,
			Duration: time.Since(start),
			WorkerID: id,
		}
	}
}

// DeleteCardsParallel deleta cards em paralelo.
func (c *Client) DeleteCardsParallel(cardIDs []string, numWorkers int) []error {
	if numWorkers < 1 {
		numWorkers = 1
	}
	if numWorkers > len(cardIDs) {
		numWorkers = len(cardIDs)
	}

	jobs := make(chan string, len(cardIDs))
	errors := make(chan error, len(cardIDs))

	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for cardID := range jobs {
				err := c.DeleteCard(cardID)
				if err != nil {
					errors <- err
				}
			}
		}()
	}

	for _, cardID := range cardIDs {
		jobs <- cardID
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(errors)
	}()

	var allErrors []error
	for err := range errors {
		allErrors = append(allErrors, err)
	}

	return allErrors
}
