package rag

import (
	"basicrag/config"
	"context"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/sirupsen/logrus"
)

func (e *RAGEngine) newChatModel(ctx context.Context) {
	model, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:  config.Config.ChatModel,
		APIKey: config.Config.APIKey,
		BaseURL: config.Config.EndPoint,
	})
	if err != nil {
		logrus.Fatalf("Failed to create chat model: %v", err)
	}

	e.ChatModel = model
}
