package dal

import (
	"basicrag/config"
	"fmt"

	"context"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

var Redis *redis.Client

func initRedis() {
	Redis = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", config.Config.Redis.Host, config.Config.Redis.Port),
		Password: "", // no password set
		DB:       config.Config.Redis.DB,
		UnstableResp3: true,
		Protocol: 2,
	})

	if err := Redis.Ping(context.Background()).Err(); err != nil {
		logrus.Fatalf("Failed to connect to Redis: %v", err)
	}
}
