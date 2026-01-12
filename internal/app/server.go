package app

import (
	"fmt"
	"os"

	"go.uber.org/zap"
	// TODO: Замените на ваши пути
	"{{MODULE_PATH}}/internal/deps"
	"{{MODULE_PATH}}/internal/router"
)

// Run запускает HTTP сервер на порту из переменной окружения PORT
// Если PORT не указан, используется порт по умолчанию {{DEFAULT_PORT}}
func Run(deps *deps.AppDeps) {
	r := router.New(deps)
	port := os.Getenv("PORT")

	if port == "" {
		// TODO: Замените {{DEFAULT_PORT}} на порт по умолчанию для вашего сервиса
		port = "{{DEFAULT_PORT}}"
	}

	addr := fmt.Sprintf(":%s", port)

	zap.L().Info("Сервер запущен", zap.String("port", addr))

	if err := r.Run(addr); err != nil {
		zap.L().Fatal("Ошибка при запуске сервера", zap.Error(err))
	}
}
