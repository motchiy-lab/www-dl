package main

import (
	"fmt"
	"log"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Port             int    `env:"PORT" envDefault:"8080"`
	Debug            bool   `env:"DEBUG" envDefault:"false"`
	CertFile         string `env:"SSL_CERT_FILE"`
	KeyFile          string `env:"SSL_KEY_FILE"`
	YtdlpDownloadDir string `env:"YTDLP_DOWNLOAD_DIR,required"`
}

// どこからでも参照できるパッケージ変数
var cfg Config

func readEnv() Config {
	_ = godotenv.Load()

	parsed, err := env.ParseAs[Config]()
	if err != nil {
		log.Fatal(err)
	}
	cfg = parsed
	fmt.Printf("%+v\n", cfg)
	return cfg
}
