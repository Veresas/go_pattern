// Package redis_db предоставляет функции для работы с Redis.
//
// Основные возможности:
//   - Инициализация подключения к Redis
//   - Универсальные функции для работы с кешем (SetCacheItem, GetCacheItem)
//   - Работа с Redis Hash (SetCacheMap, GetCacheMap, GetCacheMapByKeys)
//   - Выполнение Lua скриптов
//
// Использование:
//
//	// При старте приложения
//	redis_db.Init()
//
//	// Сохранение объекта в кеш
//	err := redis_db.SetCacheItem(ctx, redis_db.Redis, "user:123", user, time.Hour)
//
//	// Получение объекта из кеша
//	var user User
//	err := redis_db.GetCacheItem(ctx, redis_db.Redis, "user:123", &user)
//
//	// Работа с Hash
//	data := map[int]string{1: "value1", 2: "value2"}
//	err := redis_db.SetCacheMap(ctx, redis_db.Redis, "my:hash", data)
//
// Переменные окружения:
//   - REDIS_ADDR: адрес Redis сервера (по умолчанию: localhost:6379)
//   - REDIS_PASSWORD: пароль Redis (по умолчанию: пустая строка)
//   - REDIS_DB: номер базы данных (по умолчанию: 0)
//
// Примечание: Этот пакет предоставляет базовые функции для работы с Redis.
// Специфичные методы для вашего проекта (например, SetServiceID, GetServiceID)
// должны быть реализованы в этом пакете или в отдельных сервисах.
package redis_db
