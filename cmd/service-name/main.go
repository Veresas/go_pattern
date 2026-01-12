package main

import (
	// TODO: Замените на ваш модуль путь
	"{{MODULE_PATH}}/internal/app"
	"{{MODULE_PATH}}/internal/config"
	"{{MODULE_PATH}}/internal/database"
	"{{MODULE_PATH}}/internal/logger"

	// Раскомментируйте, если используете Redis
	// "{{MODULE_PATH}}/internal/redis_db"

	"go.uber.org/zap"
)

// @title {{SERVICE_NAME}} API
// @version 1.0
// @description API для {{SERVICE_DESCRIPTION}}
// @host {{API_HOST}}
// @BasePath {{API_BASE_PATH}}
func main() {
	// Загружаем конфигурацию из .env файла
	config.Load()

	// Инициализируем логгер
	zapLogger := logger.InitLogger()
	defer zapLogger.Sync()

	// Инициализируем подключение к базе данных
	database.Init()

	// Раскомментируйте, если используете Redis
	// redis_db.Init()

	// Инициализируем зависимости (repositories, services, handlers)
	deps, err := app.InitDeps()
	if err != nil {
		zap.L().Fatal("Ошибка инициализации зависимостей", zap.Error(err))
	}

	// Запускаем HTTP сервер
	app.Run(deps)
}
