package controller

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/manishmdrdev/blog/database"
	"github.com/manishmdrdev/blog/model"
)

// Blog list
func BlogList(c fiber.Ctx) error {
	// レスポンス用のデータを作成する(create the response data)
	context := fiber.Map{
		"statusText": "ok",
		"msg":        "Blog List",
	}
	// データベース接続を取得する(get the database connection)
	db := database.DBConn

	// 取得した記事を格納するスライス(slice to hold the retrieved posts data)
	var records []model.Blog

	// すべての記事を取得する(fetch all blog posts data)
	db.Find(&records)

	// 取得した記事をレスポンスに追加する(add the posts to the response)
	context["blog_records"] = records

	// ステータス200でJSONを返す(return JSON with status 200)
	c.Status(200)
	return c.JSON(context)
}

// add a blog into database
func BlogCreate(c fiber.Ctx) error {
	// レスポンス用のデータを作成する(create the response data)
	context := fiber.Map{
		"statusText": "ok",
		"msg":        "Add a blog",
	}

	// リクエストデータ格納する構造体する(struct to hold the request data)
	record := new(model.Blog)

	// リクエストの本文を構造体に変換する(parse the request body into the struct)
	if err := c.Bind().Body(&record); err != nil {
		log.Println("Error in parsing request")
		context["statusText"] = ""
		context["msg"] = "データの保存に失敗しました"
		return c.Status(400).JSON(context)
	}

	// データベースに保存する(save to the database)
	result := database.DBConn.Create(record)
	if result.Error != nil {
		log.Println("error in saving data")
		context["statusText"] = ""
		context["msg"] = "データの保存に失敗しました"
	}

	context["msg"] = "データを正常に保存しました"
	context["data"] = record

	c.Status(201)
	return c.JSON(context)
}

// update a blog
func BlogUpdate(c fiber.Ctx) error {
	// レスポンス用のデータを作成する(create the response data)
	context := fiber.Map{
		"statusText": "ok",
		"msg":        "update blog",
	}
	// URLからIDを取得する(get the ID from the URL)
	// 例(example) :  http://localhost/8000/2
	id := c.Params("id")

	// 検索結果を入れる変数を宣言する(declare a variable to hold the result)
	var record model.Blog

	// IDに一致するデータを検索する(find the record that matches the ID)
	database.DBConn.First(&record, id)

	// データがない場合は、ログが出力して終了する(if no data, log it and return)
	if record.Id == 0 {
		log.Println("データが存在しない")
		context["statusText"] = "ID:" + id + "は存在しないです。"
		context["msg"] = "データが存在しない。"
		c.Status(400)
		return c.JSON(context)
	}

	if err := c.Bind().Body(&record); err != nil {
		log.Println("リクエストの解析エラー")
	}

	result := database.DBConn.Save(record)

	if result.Error != nil {
		log.Println("データの更新中にエラーが発生しました。")
	}

	context["msg"] = "データが更新しました。"
	context["data"] = record

	c.Status(200)
	return c.JSON(context)
}

// delete a blog
func BlogDelete(c fiber.Ctx) error {
	// レスポンス用のデータを作成する(create the response data)
	context := fiber.Map{
		"statusText": "ok",
		"msg":        "Delete Blog for the given ID",
	}
	c.Status(200)
	return c.JSON(context)
}
