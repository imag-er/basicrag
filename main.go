package main

import (
	"basicrag/config"
	"basicrag/dal"
	"basicrag/rag"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/cloudwego/eino/components/document"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

const (
	prefix = "QuoiPrefix:"
	index  = "QuoiIndex"
)

func main() {
	config.InitConfig()
	dal.Init()

	ctx := context.Background()

	engine := rag.InitRAG(ctx, index, prefix)

	_,err := dal.Redis.Do(ctx, "FLUSHDB").Result()
	if err != nil {
		logrus.Fatalf("Failed to flush Redis database: %v", err)
	}	


	docs, err := engine.Loader.Load(ctx, document.Source{
		URI: "./testdata/README.md",
	})
	if err != nil {
		logrus.Fatalf("Failed to load documents: %v", err)
	}

	doc_split, err := engine.Splitter.Transform(ctx, docs)
	if err != nil {
		logrus.Fatalf("Failed to split documents: %v", err)
	}

	for _, dd := range doc_split {
		dd.ID = uuid.New().String()
		// fmt.Printf("Document ID: %s\nContent: %s\n==========\n", dd.ID, dd.Content)
	}

	
	_, err = engine.Indexer.Store(ctx, doc_split)
	if err != nil {
		logrus.Fatalf("Failed to store document embeddings: %v", err)
	}
	
	engine.InitVectorIndex(ctx)
	var query string
	for {
		fmt.Print("Enter your query >")
		_, _ = fmt.Scan(&query)
		s, err := engine.Generate(ctx, query)
		if err != nil {
			logrus.Fatalf("Failed to generate response: %v", err)
		}

		for {
			msg, err := s.Recv()
			if err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				logrus.Fatalf("Failed to receive message: %v", err)
			}
			fmt.Printf("%s", msg.Content)
		}
	}

	// to be continued.
}
