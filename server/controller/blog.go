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

func GetBlogById(c fiber.Ctx) error {
	// レスポンス用のデータを作成する (create the response data)
	context := fiber.Map{"statusText": "", "msg": ""}

	// URLからIDを取得する (get the ID from the URL)
	id := c.Params("id")

	// 検索結果を入れる変数 (variable to hold the result)
	var record model.Blog

	// IDに一致するデータを検索する (find the record that matches the ID)
	database.DBConn.First(&record, "id = ?", id)

	// データがない場合は404を返す (return 404 if no data is found)
	if record.Id == 0 {
		context["msg"] = "データが存在しません。"
		return c.Status(404).JSON(context)
	}

	// 成功レスポンスを返す (return the success response)
	context["statusText"] = "ok"
	context["msg"] = "データを取得しました。"
	context["data"] = record
	return c.Status(200).JSON(context)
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
		log.Println("リクエストの解析エラー (failed to parse request):")
		context["statusText"] = ""
		context["msg"] = "データの保存に失敗しました。"
		return c.Status(400).JSON(context)
	}

	// データベースに保存する(save to the database)
	result := database.DBConn.Create(record)
	if result.Error != nil {
		log.Println("error in saving data")
		context["statusText"] = ""
		context["msg"] = "データの保存に失敗しました"
	}

	// 成功レスポンス返す(return the success response)
	context["msg"] = "データを正常に保存しました。"
	context["data"] = record

	return c.Status(201).JSON(context)
}

// update a blog
func BlogUpdate(c fiber.Ctx) error {
	// レスポンス用のデータを作成する(create the response data)
	context := fiber.Map{
		"statusText": "",
		"msg":        "",
	}
	// URLからIDを取得する(get the ID from the URL)
	// 例(example) :  http://localhost/8000/2
	id := c.Params("id")

	// 検索結果を入れる変数を宣言する(declare a variable to hold the result)
	var record model.Blog

	// IDに一致するデータを検索する(find the record that matches the ID)
	database.DBConn.First(&record, "id = ?", id)

	// データがない場合は終了する(stop if no data is found)
	if record.Id == 0 {
		context["msg"] = "データが存在しません。"
		return c.Status(404).JSON(context)
	}

	// リクエスト本文を構造体に反映する (apply the request body to the struct)
	if err := c.Bind().Body(&record); err != nil {
		log.Println("リクエストの解析エラー (failed to parse request):", err)
		context["msg"] = "リクエストが正しくありません。"
		return c.Status(400).JSON(context)
	}

	// 変更を保存する (save the changes)
	if result := database.DBConn.Save(&record); result.Error != nil {
		log.Println("更新エラー (failed to update):", result.Error)
		context["msg"] = "データの更新に失敗しました。"
		return c.Status(500).JSON(context)
	}

	// 成功レスポンスを返す (return the success response)
	context["statusText"] = "ok"
	context["msg"] = "データを更新しました。"
	context["data"] = record
	return c.Status(200).JSON(context)
}

// delete a blog
func BlogDelete(c fiber.Ctx) error {
	// レスポンス用のデータを作成する (create the response data)
	context := fiber.Map{"statusText": "", "msg": ""}

	// URLからIDを取得する (get the ID from the URL)
	id := c.Params("id")

	// IDに一致するデータを検索する (find the record that matches the ID)
	var record model.Blog
	database.DBConn.First(&record, "id = ?", id)

	// データがない場合は終了する (stop if no data is found)
	if record.Id == 0 {
		context["msg"] = "データが存在しません。"
		return c.Status(404).JSON(context)
	}

	// データを削除する (delete the record)
	if result := database.DBConn.Delete(&record); result.Error != nil {
		log.Println("削除エラー (failed to delete):", result.Error)
		context["msg"] = "問題が発生しました。"
		return c.Status(500).JSON(context)
	}

	// 成功レスポンスを返す (return the success response)
	context["statusText"] = "ok"
	context["msg"] = "データを削除しました。"
	return c.Status(200).JSON(context)
}
