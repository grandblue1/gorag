package tests

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/grandblue1/gorag/internal/embedding/implementations"
)

func TestConcurrentEmbeddingsStress(t *testing.T) {
	oe, err := implementations.NewOnnxEmbeddings("../onnx/embedding_model/model.onnx", "../onnx/embedding_model/tokenizer.json", 4)
	if err != nil {
		t.Fatal(err)
	}
	defer oe.Close()

	var wg sync.WaitGroup
	// Much more stress: 100 goroutines, 100 iterations each
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_, err := oe.GenerateEmbedding(context.Background(), fmt.Sprintf("text %d-%d", i, j))
				fmt.Println(fmt.Sprintf("The worker %d processed iteration %d", i, j))
				if err != nil {
					t.Error(err)
				}
			}
		}(i)
	}
	wg.Wait()
}
