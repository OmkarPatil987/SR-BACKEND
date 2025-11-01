package database

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
)

var (
	EmployeeRedisClient   *redis.Client
	AttendanceRedisClient *redis.Client
)

type RedisConfig struct {
	Address  string
	Password string
	Timeout  time.Duration
}

func InitRedisConnections() {

	config := RedisConfig{
		Address:  os.Getenv("REDIS_HOST"),
		Password: os.Getenv("REDIS_PASSWORD"),
		Timeout:  5 * time.Second, // Connection timeout
	}

	EmployeeRedisClient = NewRedisClient(config, 0)
	log.Println("Employee Redis DB connected")

	AttendanceRedisClient = NewRedisClient(config, 1)
	log.Println("Attendance Redis DB connected")
}

func NewRedisClient(config RedisConfig, dbNumber int) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     config.Address,
		Password: config.Password,
		DB:       dbNumber,
	})

	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis DB %d: %v", dbNumber, err)
	}

	return rdb
}

// Close all Redis connections
func CloseRedisConnections() {
	if err := EmployeeRedisClient.Close(); err != nil {
		log.Printf("Error closing  Redis connection: %v", err)
	}

}
