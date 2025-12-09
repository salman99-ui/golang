package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type ConfigDb struct {
	DbURL string `env:"DB_URL"`
}

var Config ConfigDb

func init() {

	godotenv.Load()

	env.Parse(&Config)

	fmt.Println(Config.DbURL)

}
