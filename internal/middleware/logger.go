package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	// TODO: Замените на ваш путь к logger
	"{{MODULE_PATH}}/internal/logger"
)

// GinLogger middleware для логирования запросов
// Создает request_id для каждого запроса и логирует информацию о запросе
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Генерируем request ID
		reqID := uuid.New().String()
		zapLogger := logger.NewRequestLogger(reqID, c.Request.Method, path)
		ctx := context.WithValue(c.Request.Context(), logger.LoggerKey, zapLogger)
		c.Request = c.Request.WithContext(ctx)

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		zapLogger.Info("HTTP Request",
			zap.Int("status", statusCode),
			zap.Duration("latency", latency),
			zap.String("client_ip", clientIP),
			zap.String("method", method),
			zap.String("path", path),
		)
	}
}
