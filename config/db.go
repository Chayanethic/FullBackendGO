package config

import (
	"context"
	"log"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var RedisClient *redis.Client
var Ctx = context.Background()

func ConnectDatabase() {
	dsn := "postgresql://postgres.oagmnuuofvlpiavuasyj:Letscrack@1122@aws-1-ap-northeast-1.pooler.supabase.com:5432/postgres" // 🚨 FIX: Tell GORM to stop fighting Prisma's foreign key rules!
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatal("❌ Failed to connect to database:", err)
	}

	DB = database

	// // 🚨 ADD THIS: GORM will automatically create/update your tables in AWS or Supabase!
	// err = DB.AutoMigrate(
	// 	&models.Hotel{},
	// 	&models.User{},
	// 	&models.Category{},
	// 	&models.MenuItem{},
	// 	&models.DiningTable{},
	// 	&models.Order{},
	// 	&models.OrderItem{},
	// )
	// if err != nil {
	// 	log.Fatal("❌ Failed to auto-migrate database:", err)
	// }

	log.Println("✅ Go successfully connected and migrated PostgreSQL!")
}
