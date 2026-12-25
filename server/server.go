package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"github.com/manishmdrdev/blog/database"
	"github.com/manishmdrdev/blog/router"
)

func init() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf(".envファイルの読み込みエラー: %v", err)
	}
	// データベースに接続する(connect to the database)
	database.ConnectDB()
}

func main() {

	// GORMから準備のsql.DBを取得する(get the underlying sql.DB from GORM)
	sqlDb, err := database.DBConn.DB()
	if err != nil {
		log.Fatalf("データベース接続エラー: %v", err)
	}

	// main関数の終了時に接続閉じる(close the connection when main returns)
	defer sqlDb.Close()

	// Fiberアプリを作成する(create a new fiber app)
	app := fiber.New()

	// ルートの作成(create the route)
	router.SetupRoutes(app)

	// ポート8000でサーバーを起動する(start the server on port 8000)
	if err := app.Listen(":8000"); err != nil {
		log.Printf("サーバー起動エラー%v", err)
	}
}
