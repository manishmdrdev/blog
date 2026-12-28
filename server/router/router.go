package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/manishmdrdev/blog/controller"
)

// SetupRoutes はブログの CRUD ルートを登録する(SetupRoutes registers the blog CRUD routes.)
func SetupRoutes(app *fiber.App) {

	// 一覧取得(list all blogs)
	app.Get("/", controller.BlogList)

	// 指定したIDの記事を取得する (get the blog with the given ID)
	app.Get("/:id", controller.GetBlogById)

	// 新規追加(add a new blog)
	app.Post("/", controller.BlogCreate)

	// 指定したIDの記事を更新(update the blog with the give ID)
	app.Put("/:id", controller.BlogUpdate)

	// 指定したIDの記事を削除(delete the blog with the given ID)
	app.Delete("/:id", controller.BlogDelete)

}
