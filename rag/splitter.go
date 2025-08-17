package rag

import (
	"context"

	"github.com/cloudwego/eino-ext/components/document/transformer/splitter/markdown"
	"github.com/sirupsen/logrus"
)

func (e *RAGEngine) newSplitter(ctx context.Context) {
	splitter, err := markdown.NewHeaderSplitter(ctx, &markdown.HeaderConfig{
		Headers: map[string]string{
			"##": "title", // ** 按照##做split?
		},
	})

	if err != nil {
		logrus.Fatalf("Failed to create splitter: %v", err)
	}
	e.Splitter = splitter
}
