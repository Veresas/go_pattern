// Package model содержит структуры данных приложения.
//
// Модели представляют бизнес-сущности и используются для:
//   - Представления данных в базе данных (entity models)
//   - Сериализации/десериализации JSON (DTO - Data Transfer Objects)
//   - Валидации входных данных (request/response models)
//
// Стандартные типы моделей:
//
//	// Entity model (соответствует таблице в БД)
//	type User struct {
//		ID        string    `db:"id" json:"id"`
//		Name      string    `db:"name" json:"name"`
//		Email     string    `db:"email" json:"email"`
//		CreatedAt time.Time `db:"created_at" json:"created_at"`
//	}
//
//	// Request model
//	type CreateUserRequest struct {
//		Name  string `json:"name" binding:"required"`
//		Email string `json:"email" binding:"required,email"`
//	}
//
//	// Response model
//	type UserResponse struct {
//		ID    string `json:"id"`
//		Name  string `json:"name"`
//		Email string `json:"email"`
//	}
//
//	// Error response
//	type ErrorResponse struct {
//		Error string `json:"error"`
//	}
//
// Best practices:
//   - Разделяйте entity models (для БД) и DTO models (для API)
//   - Используйте JSON теги для сериализации
//   - Используйте binding теги для валидации (gin)
//   - Используйте db теги для работы с БД (sqlx, pgx)
//   - Создавайте отдельные модели для запросов и ответов
//   - Документируйте модели с помощью комментариев
//   - Используйте swagger теги для документации API (@name, @example)
//
// Пример использования:
//
//	var req CreateUserRequest
//	if err := c.ShouldBindJSON(&req); err != nil {
//		c.JSON(400, model.ErrorResponse{Error: err.Error()})
//		return
//	}
package model
