package database

import (
	"log"
	"os"

	"github.com/manishmdrdev/blog/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DBConn *gorm.DB

func ConnectDB() {
	// 環境変数からデータベースの接続を取得する(get the database credentials from environment variables)
	user := os.Getenv("db_user")
	password := os.Getenv("db_password")
	dbname := os.Getenv("db_name")
	dsn := user + ":" + password + "@tcp(127.0.0.1:3306)/" + dbname + "?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		log.Fatalf("データベースの接続に失敗しました。:%v", err)
	}
	log.Println("データベースの接続できました。")

	db.AutoMigrate(new(model.Blog))

	DBConn = db
}
