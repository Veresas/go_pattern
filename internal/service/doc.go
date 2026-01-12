// Package service содержит бизнес-логику приложения.
//
// Сервисы являются промежуточным слоем между handlers и repositories.
// Они инкапсулируют бизнес-логику и координируют работу с несколькими repositories.
//
// Стандартная структура сервиса:
// const mainPageServiceLoggerConf = `{"layer":"service","module":"MainPageService"}`
//
//			type UserService interface {
//				CreateUser(ctx context.Context, user *User) error
//				GetUser(ctx context.Context, id string) (*User, error)
//				UpdateUser(ctx context.Context, id string, user *User) error
//				DeleteUser(ctx context.Context, id string) error
//			}
//
//		 type UserService_UserRepository interface {
//
//		 }
//
//			type userService struct {
//				userRepo UserService_UserRepository
//				logger   *zap.Logger
//			}
//
//			func NewUserService(userRepo UserService_UserRepository) UserService {
//				return &userService{
//					userRepo: userRepo,
//					logger:   logger.NewModuleLogger("service", "UserService"),
//				}
//			}
//
//	 func .... {
//	 	log := logger.MergeLoggerFromContext(ctx, mainPageServiceLoggerConf, "name")
//		}
//
// Best practices:
//   - Сервисы должны принимать repositories через конструктор (dependency injection)
//   - Используйте интерфейсы для сервисов для упрощения тестирования
//   - Логируйте важные операции через logger.NewModuleLogger
//   - Обрабатывайте ошибки и возвращайте понятные сообщения
//   - Не используйте прямые SQL запросы - работайте только через repositories
//   - Сервисы могут использовать другие сервисы, но избегайте циклических зависимостей
//
// Пример использования:
//
//	userService := service.NewUserService(userRepo)
//	user, err := userService.GetUser(ctx, userID)
package service
