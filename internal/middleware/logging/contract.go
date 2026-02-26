package logging

import "go.uber.org/zap"

type LoggerInterface interface {
	Info(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
}
