// Package handler содержит HTTP обработчики запросов.
//
// Handlers обрабатывают HTTP запросы, валидируют входные данные,
// вызывают соответствующие сервисы и формируют HTTP ответы.
//
// Стандартная структура handler:
//
//	type UserHandler struct {
//		userService service.UserService
//		logger      *zap.Logger
//	}
//
//	func NewUserHandler(userService service.UserService) *UserHandler {
//		return &UserHandler{
//			userService: userService,
//			logger:      logger.NewModuleLogger("handler", "UserHandler"),
//		}
//	}
//
// CreateUser генерирует тестовый JWT токен
// @Summary Получить dev ID-токен
// @Description Генерирует фейковый ID-токен для разработки. Только для отладки!
// @Tags dev
// @Accept  json
// @Produce  json
// @Success 200 {object} model.TokenResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /dev/token [get]
//
//	func (h *UserHandler) CreateUser(c *gin.Context) {
//		ctx := c.Request.Context()
//		logger := logger.MergeLoggerFromContext(ctx, `{"layer":"handler","module":"UserHandler"}`, "CreateUser")
//
//		var req CreateUserRequest
//		if err := c.ShouldBindJSON(&req); err != nil {
//			c.JSON(400, model.ErrorResponse{Error: err.Error()})
//			return
//		}
//
//		user, err := h.userService.CreateUser(ctx, &req)
//		if err != nil {
//			logger.Error("Ошибка создания пользователя", zap.Error(err))
//			c.JSON(500, model.ErrorResponse{Error: "Внутренняя ошибка сервера"})
//			return
//		}
//
//		c.JSON(200, user)
//	}
//
// Best practices:
//   - Handlers должны быть тонкими - только валидация, вызов сервиса и формирование ответа
//   - Используйте logger.MergeLoggerFromContext для логирования с request_id
//   - Возвращайте понятные HTTP статус коды (200, 400, 404, 500 и т.д.)
//   - Валидируйте входные данные перед передачей в сервис
//   - Обрабатывайте ошибки и возвращайте понятные сообщения клиенту
//   - Не размещайте бизнес-логику в handlers - она должна быть в services
//
// Пример использования в router:
//
//	userHandler := handler.NewUserHandler(userService)
//	api.POST("/users", userHandler.CreateUser)
package handler
