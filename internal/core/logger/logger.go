package core_logger

import {
	"errors"
	"fmt"
	"os"

	"go.uber.org/zap"
}

type Logger struct {
	*zap.Logger

	file *os.File
}

func NewLogger(config Config) (*Logger, error) {
	zapLvl := zap.NewAtomicLevel()
	if err := zapLvl.UnmarshalText([]byte(config.LogLevel)); err != nil {
		return nil, fmt.Errorf("unmarshal log level: %w", err)
	}

  if err := os.MkdirAll(config.Folder, 0755); err != nil {
		return nil, fmt.Errorf("mkdir logg folder: %w", err)
	}

	timestamp := time.Now().UTC().Format("2006-01-02T15-04-05.000000")
	logFilePath := filepath.Join(config.Folder, fmt.Sprintf("%s.log", timestamp)) 

	logFile, err := os.OpenFile(logFilePath, os.O_CREATE | os.O_WRONLY, 0644)

	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}

	zapConfig := zap.NewDevelopmentEncoderConfig()
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02T15:04:05.000000 ")

	zapEncoder := zapcore.NewConsole Encoder(zapConfig)

	core := zapcore.NewTee(
		zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), zapLvl),
		zapcore.NewCore(encoder, zapcore.AddSync(logFile), zapLvl),
	)

	zapLogger := zap.New(core, zap.AddCaller())

	return &Logger{
		Logger: zapLogger,
		file: logFile,
	}, nil
}

func (l *Logger) Close() error {
	if err := l.file.Close(); err != nil {
		fmt.Println("failed to close application logger:", err)
	}
	return nil
}
