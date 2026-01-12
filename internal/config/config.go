package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Load загружает переменные окружения из .env файла
// Если файл не найден, использует переменные окружения системы
func Load() {
	err := godotenv.Load()

	if err != nil {
		log.Println("⚠️ .env файл не найден, используем переменные окружения")
	}
}

// GetEnv получает значение переменной окружения по ключу
// Если переменная не найдена, возвращает fallback значение
func GetEnv(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	return fallback
}
