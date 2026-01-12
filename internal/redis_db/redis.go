package redis_db

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	// TODO: Замените на ваш путь к config
	"{{MODULE_PATH}}/internal/config"
)

// RedisClient обертка над redis.Client для работы с Redis
type RedisClient struct {
	Client *redis.Client
}

var Redis *RedisClient

// Init инициализирует глобальный Redis клиент из переменных окружения
// Переменные окружения:
//   - REDIS_ADDR: адрес Redis сервера (по умолчанию: localhost:6379)
//   - REDIS_PASSWORD: пароль Redis (по умолчанию: пустая строка)
//   - REDIS_DB: номер базы данных (по умолчанию: 0)
func Init() {
	ctx := context.Background()
	addr := config.GetEnv("REDIS_ADDR", "localhost:6379")
	password := config.GetEnv("REDIS_PASSWORD", "")

	redisDB := 0
	if dbStr := config.GetEnv("REDIS_DB", ""); dbStr != "" {
		if parsed, err := strconv.Atoi(dbStr); err == nil {
			redisDB = parsed
		}
	}

	options := &redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           redisDB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}

	client := redis.NewClient(options)

	// Проверяем подключение
	_, err := client.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("❌ Ошибка подключения к Redis: %v", err)
	}

	log.Println("✅ Подключение к Redis успешно")

	Redis = &RedisClient{Client: client}
}

// NewRedisClient создает новый Redis клиент из переменных окружения (для тестирования или специальных случаев)
func NewRedisClient(ctx context.Context) (*RedisClient, error) {
	addr := config.GetEnv("REDIS_ADDR", "localhost:6379")
	password := config.GetEnv("REDIS_PASSWORD", "")

	redisDB := 0
	if dbStr := config.GetEnv("REDIS_DB", ""); dbStr != "" {
		if parsed, err := strconv.Atoi(dbStr); err == nil {
			redisDB = parsed
		}
	}

	options := &redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           redisDB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}

	client := redis.NewClient(options)

	// Проверяем подключение
	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения к Redis: %w", err)
	}

	log.Println("✅ Подключение к Redis успешно")

	return &RedisClient{Client: client}, nil
}

// Run выполняет Lua скрипт
func (c *RedisClient) Run(ctx context.Context, script *redis.Script, keys []string, args ...interface{}) *redis.Cmd {
	return script.Run(ctx, c.Client, keys, args...)
}

// Close закрывает соединение с Redis
func (c *RedisClient) Close() error {
	return c.Client.Close()
}

// SetCacheItem сохраняет объект в кеш (универсальная функция)
func SetCacheItem[T any](ctx context.Context, c *RedisClient, key string, item T, ttl time.Duration) error {
	itemJSON, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("ошибка сериализации объекта: %w", err)
	}

	if ttl > 0 {
		return c.Client.Set(ctx, key, itemJSON, ttl).Err()
	}
	return c.Client.Set(ctx, key, itemJSON, 0).Err()
}

// GetCacheItem получает объект из кеша (универсальная функция)
func GetCacheItem[T any](ctx context.Context, c *RedisClient, key string, result *T) error {
	if result == nil {
		return fmt.Errorf("result не может быть nil")
	}

	itemJSON, err := c.Client.Get(ctx, key).Result()
	if err == redis.Nil {
		return fmt.Errorf("ключ %s не найден в кеше", key)
	}
	if err != nil {
		return fmt.Errorf("ошибка получения элемента из кеша: %w", err)
	}

	err = json.Unmarshal([]byte(itemJSON), result)
	if err != nil {
		return fmt.Errorf("ошибка десериализации объекта: %w", err)
	}

	return nil
}

// SetCacheMap сохраняет мапу в Redis Hash
func SetCacheMap(ctx context.Context, c *RedisClient, hashKey string, data map[int]string) error {
	hashData := make(map[string]string, len(data))
	for k, v := range data {
		hashData[strconv.Itoa(k)] = v
	}

	err := c.Client.HSet(ctx, hashKey, hashData).Err()
	if err != nil {
		return fmt.Errorf("ошибка сохранения мапы в кеш: %w", err)
	}

	log.Printf("✅ Мапа успешно сохранена в кеш: %s (размер: %d)", hashKey, len(data))
	return nil
}

// GetCacheMap получает мапу из Redis Hash
func GetCacheMap(ctx context.Context, c *RedisClient, hashKey string) (map[int]string, error) {
	result, err := c.Client.HGetAll(ctx, hashKey).Result()
	if err != nil {
		return nil, fmt.Errorf("ошибка получения мапы из кеша: %w", err)
	}

	data := make(map[int]string, len(result))
	for k, v := range result {
		key, err := strconv.Atoi(k)
		if err != nil {
			log.Printf("⚠️ Некорректный ключ в кеше: %s", k)
			continue
		}
		data[key] = v
	}

	return data, nil
}

// GetCacheMapByKeys получает значения из Redis Hash по списку ключей
func GetCacheMapByKeys(ctx context.Context, c *RedisClient, hashKey string, keys []int) (map[int]string, error) {
	stringKeys := make([]string, len(keys))
	for i, k := range keys {
		stringKeys[i] = strconv.Itoa(k)
	}

	result, err := c.Client.HMGet(ctx, hashKey, stringKeys...).Result()
	if err != nil {
		return nil, fmt.Errorf("ошибка получения данных из кеша: %w", err)
	}

	data := make(map[int]string)
	for i, key := range keys {
		if result[i] != nil {
			if value, ok := result[i].(string); ok {
				data[key] = value
			}
		}
	}

	return data, nil
}
