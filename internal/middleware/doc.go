// Package middleware предоставляет HTTP middleware для обработки запросов.
//
// Доступные middleware:
//   - GinLogger: логирование всех HTTP запросов с request_id, методом, путем, статусом и временем выполнения
//
// Пример использования в router:
//
//	r := gin.Default()
//	r.Use(middleware.GinLogger())
//
// GinLogger создает request_id для каждого запроса и добавляет логгер в контекст,
// который можно использовать в handlers, services и repositories через logger.LoggerKey.
//
// Дополнительные middleware (auth, CORS, rate limiting и т.д.) должны быть
// реализованы в этом пакете в зависимости от требований проекта.
package middleware
