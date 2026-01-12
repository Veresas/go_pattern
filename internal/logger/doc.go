// Package logger предоставляет структурированное логирование на основе zap.
//
// Основные возможности:
//   - Инициализация логгера с настройкой уровней логирования
//   - Разделение логов по уровням (debug, info, error, combined)
//   - Ротация логов с помощью lumberjack
//   - Создание логгеров для запросов с request_id
//   - Создание модульных логгеров для разных слоев приложения
//   - Объединение логгеров запросов и модулей
//
// Переменные окружения:
//   - LOG_LEVEL: минимальный уровень логирования (debug, info, warn, error). По умолчанию: info
//   - LOGS_PATH: путь к директории с логами. По умолчанию: logs
//
// Пример использования:
//
//	// Инициализация при старте приложения
//	logger := logger.InitLogger()
//	defer logger.Sync()
//
//	// Создание логгера для запроса (обычно в middleware)
//	reqLogger := logger.NewRequestLogger(reqID, method, url)
//
//	// Создание модульного логгера
//	moduleLogger := logger.NewModuleLogger("service", "UserService")
//	moduleLogger.Info("User created", zap.String("user_id", userID))
//
//	// Объединение логгеров
//	mergedLogger := logger.MergeLoggers(reqLogger, "handler", "UserHandler", "CreateUser")
//	mergedLogger.Info("Request processed")
package logger
