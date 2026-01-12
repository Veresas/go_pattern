# Документация API

Эта директория содержит документацию API, сгенерированную с помощью Swagger.

## Генерация документации

Для генерации Swagger документации используйте `swag`:

```bash
# Установка swag
go install github.com/swaggo/swag/cmd/swag@latest

# Генерация документации
swag init -g cmd/service-name/main.go
```

Это создаст файлы:
- `docs.go` - сгенерированный код
- `swagger.json` - JSON спецификация
- `swagger.yaml` - YAML спецификация

## Swagger аннотации

Используйте аннотации в коде для документирования API:

```go
// @Summary Создать пользователя
// @Description Создает нового пользователя в системе
// @Tags users
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "Данные пользователя"
// @Success 200 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
    // ...
}
```

## Просмотр документации

После генерации документации и настройки роутера, документация будет доступна по адресу:
- `http://localhost:{PORT}/swagger/index.html`

## Настройка в router

```go
import (
    ginSwagger "github.com/swaggo/gin-swagger"
    swaggerFiles "github.com/swaggo/files"
    _ "{{MODULE_PATH}}/docs"
)

func New(deps *deps.AppDeps) *gin.Engine {
    r := gin.Default()
    
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
    
    // ...
}
```
