package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	// TODO: Замените на ваш путь к config
	"{{MODULE_PATH}}/internal/config"
)

var DB *pgxpool.Pool

// Init инициализирует подключение к базе данных PostgreSQL
// Использует переменные окружения для настройки подключения:
//   - DB_HOST: хост базы данных (по умолчанию: localhost)
//   - DB_USER: пользователь базы данных (по умолчанию: postgres)
//   - DB_PASSWORD: пароль базы данных (по умолчанию: postgres)
//   - DB_NAME: имя базы данных (по умолчанию: {{DB_NAME}})
//   - DB_PORT: порт базы данных (по умолчанию: 5432)
//
// После подключения автоматически запускаются миграции через RunMigrations
func Init() {
	// TODO: Замените {{DB_NAME}} на имя вашей базы данных
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		config.GetEnv("DB_HOST", "localhost"),
		config.GetEnv("DB_USER", "postgres"),
		config.GetEnv("DB_PASSWORD", "postgres"),
		config.GetEnv("DB_NAME", "{{DB_NAME}}"),
		config.GetEnv("DB_PORT", "5432"),
	)

	db, err := pgxpool.New(context.Background(), dsn)

	if err != nil {
		log.Fatalf("❌ Ошибка подключения к БД: %v", err)
	}

	log.Println("✅ Подключение к БД успешно")
	DB = db

	// Запускаем миграции
	if err := RunMigrations(db); err != nil {
		log.Fatalf("❌ Ошибка выполнения миграций: %v", err)
	}
}
