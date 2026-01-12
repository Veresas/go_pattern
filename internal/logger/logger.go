package logger

import (
	"context"
	"encoding/json"
	"os"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// TODO: Замените {{SERVICE_NAME}} на имя вашего сервиса
const ServiceName = "{{SERVICE_NAME}}"

type loggerKeyType struct{}

// LoggerKey используется для хранения логгера в контексте
var LoggerKey = loggerKeyType{}

// InitLogger инициализирует логгер. Минимальный уровень берётся из переменной окружения LOG_LEVEL
// Возможные значения: debug, info, warn, error. По умолчанию: info
// Путь к логам берётся из переменной окружения LOGS_PATH, по умолчанию: logs
func InitLogger() *zap.Logger {
	minLevel := getMinLevelFromEnv()
	logsPath := getLogsPathFromEnv()

	// Создаем директорию для логов, если не существует
	if err := os.MkdirAll(logsPath, 0755); err != nil {
		// Если не удалось создать директорию, используем текущую директорию
		logsPath = "logs"
		os.MkdirAll(logsPath, 0755)
	}

	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "timestamp"
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder

	encoder := zapcore.NewJSONEncoder(encoderCfg)

	infoWS := zapcore.AddSync(&lumberjack.Logger{
		Filename:   logsPath + "/info.log",
		MaxSize:    10,
		MaxAge:     30,
		MaxBackups: 5,
	})

	errorWS := zapcore.AddSync(&lumberjack.Logger{
		Filename:   logsPath + "/error.log",
		MaxSize:    10,
		MaxAge:     30,
		MaxBackups: 5,
	})

	combinedWS := zapcore.AddSync(&lumberjack.Logger{
		Filename:   logsPath + "/combined.log",
		MaxSize:    20,
		MaxAge:     30,
		MaxBackups: 5,
	})

	// Отдельный файл для DEBUG-логов
	debugWS := zapcore.AddSync(&lumberjack.Logger{
		Filename:   logsPath + "/debug.log",
		MaxSize:    10,
		MaxAge:     30,
		MaxBackups: 5,
	})

	// Разные уровни с учётом минимального уровня
	debugLevel := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
		return l == zapcore.DebugLevel && minLevel <= zapcore.DebugLevel
	})
	infoLevel := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
		return (l >= zapcore.InfoLevel && l < zapcore.ErrorLevel) && minLevel <= l
	})
	errorLevel := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
		return l >= zapcore.ErrorLevel && minLevel <= l
	})
	allLevels := zap.LevelEnablerFunc(func(l zapcore.Level) bool {
		return l >= minLevel
	})

	core := zapcore.NewTee(
		zapcore.NewCore(encoder, debugWS, debugLevel),
		zapcore.NewCore(encoder, infoWS, infoLevel),
		zapcore.NewCore(encoder, errorWS, errorLevel),
		zapcore.NewCore(encoder, combinedWS, allLevels),
	)

	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	zap.ReplaceGlobals(logger) // Теперь можно использовать zap.L()
	return logger
}

func NewRequestLogger(reqID string, method string, url string) *zap.Logger {
	zapLogger := zap.L()
	if reqID == "" {
		reqID = uuid.New().String()
	}
	zapLogger = zapLogger.With(
		zap.String("service", ServiceName),
		zap.String("request_id", reqID),
	)
	if method != "" {
		zapLogger = zapLogger.With(zap.String("method", method))
	}
	if url != "" {
		zapLogger = zapLogger.With(zap.String("url", url))
	}
	return zapLogger
}

// NewModuleLogger создает логгер с полями service, layer и module
// layer: "handler" | "service" | "repository" | "middleware" | "config"
// module: название конкретного модуля (например "FileService", "FileRepo")
func NewModuleLogger(layer, module string) *zap.Logger {
	return zap.L().With(
		zap.String("service", ServiceName),
		zap.String("layer", layer),
		zap.String("module", module),
	)
}

// MergeLoggers объединяет логгер запроса с полями модуля (layer, module и func_name).
// Возвращает новый логгер со всеми полями из requestLogger (request_id, method, url, service)
// и дополнительными полями layer, module и func_name. Исходный requestLogger не изменяется.
// layer: "handler" | "service" | "repository" | "middleware" | "config"
// module: название конкретного модуля (например "FileService", "FileRepo")
// func_name: название функции, в которой записался лог
func MergeLoggers(requestLogger *zap.Logger, layer, module, funcName string) *zap.Logger {
	return requestLogger.With(
		zap.String("layer", layer),
		zap.String("module", module),
		zap.String("func_name", funcName),
	)
}

// ModuleLoggerConfig представляет конфигурацию модульного логгера в JSON формате
type ModuleLoggerConfig struct {
	Layer  string `json:"layer"`  // "handler" | "service" | "repository" | "middleware" | "config"
	Module string `json:"module"` // название конкретного модуля
}

// MergeLoggerFromContext объединяет логгер из контекста с полями модуля из JSON конфига.
// Берет логгер запроса из контекста и добавляет поля layer, module и func_name.
// Если логгера нет в контексте, использует глобальный логгер.
// configJSON: JSON строка с полями {"layer": "handler", "module": "FileHandler"}
// funcName: название функции, в которой записался лог
func MergeLoggerFromContext(ctx context.Context, configJSON string, funcName string) *zap.Logger {
	requestLogger, ok := ctx.Value(LoggerKey).(*zap.Logger)
	if !ok {
		requestLogger = zap.L()
	}

	var config ModuleLoggerConfig
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
		// Если не удалось распарсить JSON, возвращаем логгер без дополнительных полей
		return requestLogger
	}

	return MergeLoggers(requestLogger, config.Layer, config.Module, funcName)
}

// getMinLevelFromEnv парсит LOG_LEVEL и возвращает zapcore.Level. По умолчанию info
func getMinLevelFromEnv() zapcore.Level {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	switch raw {
	case "debug":
		return zapcore.DebugLevel
	case "info", "":
		return zapcore.InfoLevel
	case "warn", "warning":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "dpanic":
		return zapcore.DPanicLevel
	case "panic":
		return zapcore.PanicLevel
	case "fatal":
		return zapcore.FatalLevel
	default:
		// Некорректное значение — по умолчанию info
		return zapcore.InfoLevel
	}
}

// getLogsPathFromEnv возвращает путь к директории логов из переменной окружения LOGS_PATH
// По умолчанию: logs
func getLogsPathFromEnv() string {
	path := strings.TrimSpace(os.Getenv("LOGS_PATH"))
	if path == "" {
		return "logs"
	}
	return path
}
