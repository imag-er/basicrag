package rag

import (
	"basicrag/dal"
	"context"

	"github.com/cloudwego/eino-ext/components/indexer/redis"
	"github.com/sirupsen/logrus"
)

// ** indexer作用: 将embedder生成的向量存储到数据库中

func (e *RAGEngine) newIndexer(ctx context.Context) {
	indexer, err := redis.NewIndexer(ctx, &redis.IndexerConfig{
		Client:           dal.Redis,
		KeyPrefix:        e.prefix,
		DocumentToHashes: nil,
		BatchSize:        10,
		Embedding:        e.Embedder,
	})
	if err != nil {
		logrus.Fatalf("Failed to create indexer: %v", err)
	}

	e.Indexer = indexer

}

func (e *RAGEngine) InitVectorIndex(ctx context.Context) {

	_, err := dal.Redis.Do(ctx, "FT.INFO", e.indexName).Result()
	if err != nil {
		createIndexArgs := []interface{}{
			"FT.CREATE", e.indexName,
			"ON", "HASH",
			"PREFIX", "1", e.prefix,
			"SCHEMA",
			"content", "TEXT",
			"vector_content", "VECTOR", "FLAT",
			"6",
			"TYPE", "FLOAT32",
			"DIM", e.dimension,
			"DISTANCE_METRIC", "COSINE",
		}

		if _, err := dal.Redis.Do(ctx, createIndexArgs...).Result(); err != nil {
			logrus.Fatalf("Failed to create vector index: %v", err)
		}

		_, err := dal.Redis.Do(ctx, "FT.INFO", e.indexName).Result()
		if err != nil {
			logrus.Fatalf("Failed to initialize vector index: %v", err)
		}
	}

}
