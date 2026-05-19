package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWorkerPool_Integration(t *testing.T) {
	// Створюємо локальний тестовий сервер, який миттєво повертає 200 OK та потрібний JSON
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"choices": [{"message": {"role": "assistant", "content": "optimized"}}]}`))
	}))
	defer server.Close()

	// Створюємо клієнт
	client := NewAIClient("fake-key", "gpt-4")

	// О her головна магія: перенаправляємо запити клієнта на наш локальний тестовий сервер!
	client.BaseURL = server.URL

	// Створюємо пул воркерів
	pool := NewWorkerPool(client, 2)
	jobs := []Job{
		{FileID: 1, CodeBody: "func main() {}"},
		{FileID: 2, CodeBody: "func test() {}"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Запускаємо пул
	results := pool.Run(ctx, jobs)

	// Перевіряємо результати
	assert.Len(t, results, 2)

	// Оскільки воркери працюють конкурентно, перевіримо обидва результати в циклі
	for _, res := range results {
		assert.NoError(t, res.Err)
		assert.Equal(t, "optimized", res.RefactoredCode)
	}
}

func FuzzAnalyzeCode(f *testing.F) {
	f.Add("func code() { return 1 }")
	f.Fuzz(func(t *testing.T, code string) {
		client := NewAIClient("fake-key", "gpt-4")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
		defer cancel()
		_, _ = client.AnalyzeCodeWithRetry(ctx, code)
	})
}

func BenchmarkWorkerPool(b *testing.B) {
	client := NewAIClient("fake-key", "gpt-4")
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = client.AnalyzeCodeWithRetry(ctx, "package main")
	}
}
