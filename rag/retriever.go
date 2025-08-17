package rag

import (
	"basicrag/dal"
	"context"

	"github.com/cloudwego/eino-ext/components/retriever/redis"
	"github.com/sirupsen/logrus"
)

// ** retriever作用: db.search(vectorize(userinput))

func (e *RAGEngine) newRetriever(ctx context.Context) {
	retriever, err := redis.NewRetriever(ctx, &redis.RetrieverConfig{
		Client:            dal.Redis,
		Index:             e.indexName,
		VectorField:       "vector_content",
		DistanceThreshold: nil,
		Dialect:           2,
		ReturnFields:      []string{"vector_content", "content"},
		DocumentConverter: nil,
		TopK:              3,
		Embedding:         e.Embedder,
	})
	if err != nil {
		logrus.Fatalf("Failed to create retriever: %v", err)
	}

	e.Retriever = retriever

}
