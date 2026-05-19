package main

import (
	"context"
	"fmt"
	"time"

	"test/internal/ai" // <--- ОСЬ ЦЕЙ РЯДОК МАЄ БУТИ ТАКИМ
)

func main() {
	fmt.Println("[INIT] Starting AI Refactoring Microservice...")

	client := ai.NewAIClient("fake-api-key-for-now", "gpt-4")
	pool := ai.NewWorkerPool(client, 2)

	batchJobs := []ai.Job{
		{FileID: 1, CodeBody: "func add(a, b int) int { return a + b }"},
		{FileID: 2, CodeBody: "func multiply(x, y int) int { return x * y }"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Printf("[POOL] Running batch processing with %d jobs...\n", len(batchJobs))
	results := pool.Run(ctx, batchJobs)

	fmt.Println("[SUCCESS] Finished batch processing.")
	for _, res := range results {
		if res.Err != nil {
			fmt.Printf("File %d failed: %v\n", res.FileID, res.Err)
		} else {
			fmt.Printf("File %d processed: %s\n", res.FileID, res.RefactoredCode)
		}
	}
}
