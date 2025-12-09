package test

import (
	"fmt"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func GetConfig(name string, file string, path string) (*viper.Viper, error) {
	config := viper.New()

	config.SetConfigName(name)
	config.SetConfigType(file)
	config.AddConfigPath(path)

	err := config.ReadInConfig()

	return config, err
}

func TestViper(t *testing.T) {

	config, err := GetConfig("config", "json", "..")

	assert.Nil(t, err)

	name := config.GetString("app.name")

	assert.NotNil(t, name)

}

func TestViperEnv(t *testing.T) {

	// config, err := GetConfig("config", "env", "..")

	// godotenv.Load(".env")

	config := viper.New()

	config.SetConfigFile(".env")
	config.AddConfigPath("..")

	err := config.ReadInConfig()

	assert.Nil(t, err)

	name := config.GetString("DB_URL")

	fmt.Println(name)

	// assert.NotNil(t, name)

}
