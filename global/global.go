package global

import (
	"context"
	"fmt"
	"log"

	"go-gin-demo/config"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DBClient *gorm.DB
var RedisClient *redis.Client

func GetDB() *gorm.DB {
	// 假设 global.DB 是全局数据库连接对象
	return DBClient
}

// InitMySQL 初始化MySQL连接
func InitMySQL() {
	cfg := config.AppConfig.Database
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local&sql_mode=ALLOW_INVALID_DATES",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DbName)

	var err error
	DBClient, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Info), // 启用SQL日志
		DisableForeignKeyConstraintWhenMigrating: true,                                // 禁用外键约束自动创建
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	log.Println("MySQL connected successfully")
}

// InitRedis 初始化Redis连接
func InitRedis() {
	cfg := config.AppConfig.Redis
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.Db,
	})

	// 测试连接
	ctx := context.Background()
	_, err := RedisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("failed to connect redis: %v", err)
	}
	log.Println("Redis connected successfully")
}

// CloseDB 关闭数据库连接
func CloseDB() {
	if DBClient != nil {
		sqlDB, err := DBClient.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}

// CloseRedis 关闭Redis连接
func CloseRedis() {
	if RedisClient != nil {
		RedisClient.Close()
	}
}
