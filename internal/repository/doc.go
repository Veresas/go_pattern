// Package repository содержит код для работы с базой данных.
//
// Repositories инкапсулируют логику доступа к данным и предоставляют
// абстракцию над базой данных для сервисов.
//
// Стандартная структура repository:
//
//	type UserRepo struct {
//		db     *pgxpool.Pool
//		logger *zap.Logger
//	}
//
//	func NewUserRepo(db *pgxpool.Pool) *UserRepo {
//		return &userRepo{
//			db:     db,
//			logger: logger.NewModuleLogger("repository", "UserRepo"),
//		}
//	}
//
//	func (r *userRepo) GetByID(ctx context.Context, id string) (*User, error) {
//		logger := logger.MergeLoggerFromContext(ctx, `{"layer":"repository","module":"UserRepo"}`, "GetByID")
//		var user User
//		err := r.db.QueryRow(ctx, "SELECT id, name, email FROM users WHERE id = $1", id).
//			Scan(&user.ID, &user.Name, &user.Email)
//		if err != nil {
//			logger.Error("Ошибка получения пользователя", zap.Error(err), zap.String("user_id", id))
//			return nil, err
//		}
//		return &user, nil
//	}
//
//	var _ service.UserService_UserRepository = (*UserRepo)(nil)
//
// Best practices:
//   - Используйте интерфейсы для repositories для упрощения тестирования
//   - Всегда передавайте context.Context в методы для отмены операций и логирования
//   - Используйте prepared statements или параметризованные запросы для безопасности
//   - Логируйте ошибки через logger.MergeLoggerFromContext
//   - Возвращайте понятные ошибки (например, sql.ErrNoRows для "не найдено")
//   - Не размещайте бизнес-логику в repositories - только работа с БД
//   - Используйте транзакции для операций, требующих атомарности
//
// Пример использования:
//
//	userRepo := repository.NewUserRepo(database.DB)
//	user, err := userRepo.GetByID(ctx, userID)
package repository
