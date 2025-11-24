package config

import (
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Log *logrus.Logger

func SetupLogger() {
	var initializedLog = logrus.New()
	initializedLog.SetOutput(&lumberjack.Logger{
		Filename:   "../logs/application.log",
		MaxSize:    10,
		MaxBackups: 3,
		MaxAge:     7,
		Compress:   true,
	})

	Log = initializedLog
}
