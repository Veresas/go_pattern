# Миграции базы данных

Эта директория содержит миграции базы данных для проекта.

## Формат файлов миграций

Миграции должны следовать формату:
- `{version}_{name}.up.sql` - миграция вверх (создание/изменение)
- `{version}_{name}.down.sql` - миграция вниз (откат)

Пример:
- `000001_create_users_table.up.sql`
- `000001_create_users_table.down.sql`
- `000002_add_email_to_users.up.sql`
- `000002_add_email_to_users.down.sql`

## Версионирование

Версии должны быть последовательными и уникальными. Рекомендуется использовать формат:
- `000001`, `000002`, `000003` и т.д.

## Создание миграций

1. Создайте файл `{version}_{name}.up.sql` с SQL для применения миграции
2. Создайте файл `{version}_{name}.down.sql` с SQL для отката миграции
3. Убедитесь, что миграции идемпотентны (можно безопасно применять несколько раз)

## Пример миграции

### 000001_create_users_table.up.sql
```sql
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
```

### 000001_create_users_table.down.sql
```sql
DROP INDEX IF EXISTS idx_users_email;
DROP TABLE IF EXISTS users;
```

## Применение миграций

Миграции применяются автоматически при старте приложения через `database.Init()`.

Для ручного применения миграций используйте инструмент `golang-migrate`:

```bash
# Применить все миграции
migrate -path migrations -database "postgres://user:pass@localhost/dbname?sslmode=disable" up

# Откатить последнюю миграцию
migrate -path migrations -database "postgres://user:pass@localhost/dbname?sslmode=disable" down 1
```

## Best Practices

1. **Всегда создавайте down миграции** для возможности отката
2. **Используйте IF EXISTS/IF NOT EXISTS** для идемпотентности
3. **Не изменяйте существующие миграции** - создавайте новые
4. **Тестируйте миграции** на тестовой БД перед применением на продакшене
5. **Документируйте сложные миграции** комментариями в SQL
