package configs

import (
	"github.com/spf13/viper"
)

type Config struct {
	Port        string
	ServiceBURL string
}

func LoadConfig() *Config {
	viper.AutomaticEnv()

	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")

	_ = viper.ReadInConfig()

	port := viper.GetString("PORT")
	if port == "" {
		port = "8080"
	}

	serviceBURL := viper.GetString("SERVICE_B_URL")
	if serviceBURL == "" {
		serviceBURL = "http://localhost:8081"
	}

	return &Config{
		Port:        port,
		ServiceBURL: serviceBURL,
	}
}
