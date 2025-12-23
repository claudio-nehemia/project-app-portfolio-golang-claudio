package logger

import "go.uber.org/zap"

var Log *zap.Logger

func InitLogger() error {
	var err error
	config := zap.NewProductionConfig()
	config.OutputPaths = []string{"stdout"}
	
	Log, err = config.Build()
	if err != nil {
		return err
	}
	
	return nil
}

func Sync() {
	if Log != nil {
		Log.Sync()
	}
}
