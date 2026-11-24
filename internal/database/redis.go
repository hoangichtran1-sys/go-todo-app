package database

import (
	"github.com/redis/go-redis/v9"
)

// var Ctx = context.Background()

func NewRedisClient(addr string, password string) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
		Password: password,
		DB: 0,
	})

	return rdb
}