package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/manishmdrdev/blog/database"
)

func init() {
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
	app.Get("/", func(c fiber.Ctx) error {
		// JSONでメッセージを返す(return a message a JSON)
		return c.JSON(fiber.Map{
			"message": "Welcome to Blog Application"})
	})

	// ポート8000でサーバーを起動する(start the server on port 8000)
	if err := app.Listen(":8000"); err != nil {
		log.Printf("サーバー起動エラー%v", err)
	}
}
