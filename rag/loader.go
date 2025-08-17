package rag

import (
	"context"

	"github.com/cloudwego/eino-ext/components/document/loader/file"
	"github.com/sirupsen/logrus"
)

func (e *RAGEngine) newLoader(ctx context.Context) {
	loader, err := file.NewFileLoader(ctx, &file.FileLoaderConfig{
		UseNameAsID: true,
		Parser:      nil,
	})
	if err != nil {
		logrus.Fatalf("Failed to create file loader: %v", err)
	}
	e.Loader = loader
}
