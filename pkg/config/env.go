package config

import (
	"log"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPass     string `mapstructure:"DB_PASS"`
	DBName     string `mapstructure:"DB_NAME"`
	ServerPort string `mapstructure:"SERVER_PORT"`
	ApiTimeout string `mapstructure:"API_TIMEOUT"`
}

func LoadConfig() *Config {
	var cfg Config

	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Println("Aviso: Arquivo .env não encontrado, buscando nas variáveis de ambiente.")
	}

	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatal("Erro ao carregar configurações:", err)
	}

	loadFromEnv(&cfg)

	return &cfg
}

func loadFromEnv(cfg *Config) {
	if cfg.DBHost == "" {
		cfg.DBHost = os.Getenv("DB_HOST")
	}
	if cfg.DBPort == "" {
		cfg.DBPort = os.Getenv("DB_PORT")
	}
	if cfg.DBUser == "" {
		cfg.DBUser = os.Getenv("DB_USER")
	}
	if cfg.DBPass == "" {
		cfg.DBPass = os.Getenv("DB_PASS")
	}
	if cfg.DBName == "" {
		cfg.DBName = os.Getenv("DB_NAME")
	}
	if cfg.ServerPort == "" {
		cfg.ServerPort = os.Getenv("SERVER_PORT")
	}

	if cfg.ApiTimeout == "" {
		cfg.ApiTimeout = os.Getenv("API_TIMEOUT")
	}
}
