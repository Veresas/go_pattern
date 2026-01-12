// Package router настраивает HTTP роутинг приложения.
//
// Router определяет маршруты, применяет middleware и связывает
// HTTP endpoints с соответствующими handlers.
//
// Стандартная структура router:
//
//	func New(deps *deps.AppDeps) *gin.Engine {
//		r := gin.Default()
//
//		// Глобальные middleware
//		r.Use(middleware.GinLogger())
//		r.Use(middleware.CORSMiddleware())
//
//		// API routes
//		api := r.Group("/api")
//		{
//			initUserRoutes(api, deps)
//			initAuthRoutes(api, deps)
//			api.GET("/ping", handler.Ping)
//		}
//
//		// Internal routes (service-to-service)
//		internal := r.Group("/internal")
//		internal.Use(middleware.InternalMiddleware())
//		{
//			initInternalRoutes(internal, deps)
//		}
//
//		r.NoRoute(func(c *gin.Context) {
//			c.JSON(404, gin.H{"error": "not found"})
//		})
//
//		return r
//	}
//
//	func initUserRoutes(api *gin.RouterGroup, deps *deps.AppDeps) {
//		users := api.Group("/users")
//		{
//			users.POST("", deps.Handler.UserHandler.CreateUser)
//			users.GET("/:id", deps.Handler.UserHandler.GetUser)
//			users.PUT("/:id", deps.Handler.UserHandler.UpdateUser)
//			users.DELETE("/:id", deps.Handler.UserHandler.DeleteUser)
//		}
//	}
//
// Best practices:
//   - Группируйте связанные маршруты в отдельные функции (initUserRoutes, initAuthRoutes и т.д.)
//   - Используйте middleware для общей логики (логирование, CORS, аутентификация)
//   - Разделяйте публичные и внутренние (service-to-service) маршруты
//   - Используйте RESTful conventions для именования endpoints
//   - Добавляйте обработчик NoRoute для неизвестных маршрутов
//   - Документируйте API с помощью Swagger (swaggo/gin-swagger)
//
// Пример структуры маршрутов:
//   - GET    /api/users          - список пользователей
//   - GET    /api/users/:id      - получить пользователя
//   - POST   /api/users          - создать пользователя
//   - PUT    /api/users/:id      - обновить пользователя
//   - DELETE /api/users/:id      - удалить пользователя
package router
