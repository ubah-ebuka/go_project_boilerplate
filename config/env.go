package config

import (
	"time"

	"github.com/spf13/viper"
)

type EnvStruct struct {
	AppName     string `mapstructure:"APP_NAME"`
	AppMode     string `mapstructure:"APP_MODE"`
	AppUrl      string `mapstructure:"APP_URL"`
	AppTimezone string `mapstructure:"APP_TIMEZONE"`

	//DB
	DBConnection   string `mapstructure:"DB_CONNECTION"`
	DBHost         string `mapstructure:"DB_HOST"`
	DBPort         string `mapstructure:"DB_PORT"`
	DBDatabase     string `mapstructure:"DB_DATABASE"`
	DBUsername     string `mapstructure:"DB_USERNAME"`
	DBPassword     string `mapstructure:"DB_PASSWORD"`
	DBMaxIdleConns int    `mapstructure:"DB_MAX_IDLE_CONNS"`
	DBMaxOpenConns int    `mapstructure:"DB_MAX_OPEN_CONNS"`

	AppFrontendUrl string        `mapstructure:"APP_FRONTEND_URL"`
	JwtSecret      string        `mapstructure:"JWT_SECRET"`
	JwtExpiration  time.Duration `mapstructure:"JWT_EXPIRATION"`

	AppDomain string `mapstructure:"APP_DOMAIN"`
}

var Env EnvStruct

func LoadEnv() {
	viper.SetConfigFile("../.env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		Log.Error("No .env file, using system env only!")
	}

	if err := viper.Unmarshal(&Env); err != nil {
		Log.Error("Unable to decode config, " + err.Error())
	}
}
