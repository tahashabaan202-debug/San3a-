package logger

import (
	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
)


func GetLogger() *zap.Logger	{
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	return logger
}

// Initialize the logger for learning purposes. In production, you might want to configure it differently (e.g., log to a file, use JSON formatter, etc.).
var log = logrus.New()

func Init() {
	log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
}

func Info(args ...interface{}) {
	log.Info(args...)
}

func Error(args ...interface{}) {
	log.Error(args...)
}

func Debug(args ...interface{}) {
	log.Debug(args...)
}

func Warn(args ...interface{}) {
	log.Warn(args...)
}