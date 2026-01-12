// Package deps определяет структуры зависимостей приложения.
//
// Deps (dependencies) - это централизованное место для хранения
// всех зависимостей приложения (repositories, services, handlers).
// Это упрощает dependency injection и управление зависимостями.
//
// Стандартная структура зависимостей:
//
//	type RepoDeps struct {
//		UserRepo    repository.UserRepository
//		OrderRepo   repository.OrderRepository
//		// ... другие repositories
//	}
//
//	type SvcDeps struct {
//		UserService  service.UserService
//		OrderService service.OrderService
//		// ... другие services
//	}
//
//	type HandlerDeps struct {
//		UserHandler  *handler.UserHandler
//		OrderHandler *handler.OrderHandler
//		// ... другие handlers
//	}
//
//	type AppDeps struct {
//		Repo    *RepoDeps
//		Svc     *SvcDeps
//		Handler *HandlerDeps
//	}
//
// Использование:
//
//	// В app/bootstrap.go
//	deps, err := app.InitDeps()
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// В router
//	func New(deps *deps.AppDeps) *gin.Engine {
//		// Используем deps.Handler.UserHandler
//	}
//
// Best practices:
//   - Группируйте зависимости по типам (Repo, Svc, Handler)
//   - Используйте интерфейсы для repositories и services
//   - Инициализируйте все зависимости в app.InitDeps
//   - Передавайте AppDeps в router и другие компоненты
//   - Это упрощает тестирование - можно легко подменить зависимости
//
// Пример инициализации:
//
//	repoDeps := &deps.RepoDeps{
//		UserRepo:  repository.NewUserRepo(database.DB),
//		OrderRepo: repository.NewOrderRepo(database.DB),
//	}
//
//	svcDeps := &deps.SvcDeps{
//		UserService:  service.NewUserService(repoDeps.UserRepo),
//		OrderService: service.NewOrderService(repoDeps.OrderRepo),
//	}
package deps
