package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// RunMigrations выполняет миграции базы данных из директории migrations
// TODO: Если миграции находятся в другом месте (например, internal/database/migration),
// измените путь в переменной relPath
func RunMigrations(pool *pgxpool.Pool) error {
	log.Println("🔄 Запуск миграций...")

	// 1. Проверяем подключение
	connStr := pool.Config().ConnString()
	log.Println("🔗 Строка подключения:", connStr)

	// Используем pgx5 как имя драйвера
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Println("❌ Ошибка открытия соединения:", err)
		return err
	}
	defer db.Close()

	// 2. Проверяем доступ к файлам миграций
	// TODO: Измените путь к миграциям, если они находятся в другом месте
	relPath := filepath.Join("migrations")
	posixPath := filepath.ToSlash(relPath)
	migrPath := "file://" + posixPath
	if _, err := os.Stat("migrations"); err != nil {
		log.Println("❌ Ошибка доступа к папке миграций:", err)
		return err
	}
	log.Println("📂 Путь к миграциям:", migrPath)

	// 3. Инициализируем мигратор
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Println("❌ Ошибка инициализации драйвера:", err)
		return err
	}

	m, err := migrate.NewWithDatabaseInstance(
		migrPath,
		"postgres",
		driver,
	)
	if err != nil {
		log.Println("❌ Ошибка создания мигратора:", err)
		return err
	}

	// 4. Запускаем миграции
	log.Println("🔼 Применяем миграции...")
	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		log.Println("❌ Ошибка применения миграций:", err)
		return err
	}

	log.Println("✅ Миграции успешно применены (или уже актуальны)")
	return nil
}
