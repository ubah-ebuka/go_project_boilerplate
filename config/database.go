package config

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

type connectionStruct struct {
	driver   string
	database string
	host     string
	port     string
	username string
	password string
}

var connections = map[string]connectionStruct{
	"mysql": {
		driver:   "mysql",
		database: Env.DBDatabase,
		host:     Env.DBHost,
		port:     Env.DBPort,
		username: Env.DBUsername,
		password: Env.DBPassword,
	},
}

func ConnectDB() {
	defaultCon, ok := connections[Env.DBConnection]

	if !ok {
		Log.Error("Invalid DB Connection")
		panic("Failed to connect mysql database")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=true&loc=Local", defaultCon.username, defaultCon.password, defaultCon.host, defaultCon.port, defaultCon.database)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		Log.Error("Failed to connect mysql database")
		panic("Failed to connect mysql database")
	}

	DB = db
}

func DisconnectDB() {
	dbSql, err := DB.DB()

	if err != nil {
		Log.Error("Failed to disconnect mysql database")
		panic("Failed to disconnect mysql database")
	}

	dbSql.Close()
}
