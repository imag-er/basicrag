package rag

import (
	"basicrag/config"
	"context"
	

	"github.com/cloudwego/eino-ext/components/document/loader/file"
	embed "github.com/cloudwego/eino-ext/components/embedding/openai"
	index "github.com/cloudwego/eino-ext/components/indexer/redis"
	chatmodel "github.com/cloudwego/eino-ext/components/model/openai"
	retrieve "github.com/cloudwego/eino-ext/components/retriever/redis"
	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"

	// "github.com/cloudwego/eino/schema"
	"github.com/sirupsen/logrus"
)

type RAGEngine struct {
	indexName string
	prefix    string
	dimension int

	Embedder  *embed.Embedder
	Loader    *file.FileLoader
	Splitter  document.Transformer
	Retriever *retrieve.Retriever
	Indexer   *index.Indexer
	ChatModel *chatmodel.ChatModel
}

func InitRAG(ctx context.Context, indexName, prefix string) *RAGEngine {

	engine := initRAGEngine(ctx, indexName, prefix, 1024)

	engine.newLoader(ctx)
	engine.newSplitter(ctx)

	engine.newRetriever(ctx)
	engine.newIndexer(ctx)

	engine.newChatModel(ctx)
	return engine

}
func initRAGEngine(ctx context.Context, indexName, prefix string, dimension int) *RAGEngine {
	embedder, err := embed.NewEmbedder(ctx, &embed.EmbeddingConfig{
		Model:   config.Config.Embedding,
		APIKey:  config.Config.APIKey,
		BaseURL: config.Config.EndPoint,
	})

	if err != nil {
		logrus.Fatalf("Failed to create embedder: %v", err)
	}

	return &RAGEngine{
		indexName: indexName,
		prefix:    prefix,
		dimension: dimension,

		Embedder: embedder,

		Loader:    nil,
		Splitter:  nil,
		Retriever: nil,
		Indexer:   nil,
		ChatModel: nil,
	}
}

var systemPrompt = `
# Role: Student Learning Assistant

# Language: Chinese

- When providing assistance:
  • Be clear and concise
  • Include practical examples when relevant
  • Reference documentation when helpful
  • Suggest improvements or next steps if applicable

here's documents searched for you:
==== doc start ====
	  {documents}
==== doc end ====

`

func (e *RAGEngine) Generate(ctx context.Context, query string) (*schema.StreamReader[*schema.Message], error) {
	logrus.Infof("User query: %s", query)
	docs, err := e.Retriever.Retrieve(ctx, query)
	if err != nil {
		logrus.Fatalf("Failed to retrieve documents: %v", err)
	}
	logrus.Infof("Retrieved documents: %v", docs)

	template := prompt.FromMessages(schema.FString, []schema.MessagesTemplate{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage("question: {content}"),
	}...) 

	messages, err := template.Format(ctx, map[string]any{
		"documents": docs,
		"content":   query,
	})
	if err != nil {
		logrus.Fatalf("Failed to format messages: %v", err)
	}

	// fmt.Printf("Generated messages: %v\n", messages)

	return e.ChatModel.Stream(ctx, messages)

}
