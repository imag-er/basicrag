package config

import (
	"fmt"
	"os"
	"sync"

	"github.com/spf13/viper"

	"github.com/joho/godotenv"

	 "github.com/sirupsen/logrus"
)

type config struct {
	APIKey    string
	EndPoint  string
	Embedding string
	ChatModel string
	Redis     struct {
		Host string
		Port int
		DB   int
	}
}

var Config *config
var once sync.Once

func InitConfig() {
	once.Do(func() {
		
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("./config")
		if err := viper.ReadInConfig(); err != nil {
			panic(err)
		}
		if err := viper.Unmarshal(&Config); err != nil {
			panic(err)
		}
		
		godotenv.Load()
		if res := os.Getenv("OPENAI_API_KEY"); res != "" {
			Config.APIKey = fmt.Sprintf(Config.APIKey, res)
		} else {
			logrus.Fatal("OPENAI_API_KEY is not set in environment variables")
		}

		if res := os.Getenv("OPENAI_API_ENDPOINT"); res != "" {
			Config.EndPoint = fmt.Sprintf(Config.EndPoint, res)
		} else {
			logrus.Fatal("OPENAI_API_ENDPOINT is not set in environment variables")
		}

	})
}
