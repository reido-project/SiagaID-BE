package facilities

import (
	"github.com/doug-martin/goqu/v9"
	"github.com/gofiber/fiber/v3"
)

func Register(app *fiber.App, db *goqu.Database) {
	repository := newRepository(db)
	service := newService(repository)
	handler := newHandler(service)

	facilities := app.Group("/facilities")

	facilities.Get("/", handler.search)
	facilities.Get("/nearby", handler.nearby)
	facilities.Get("/:id", handler.detail)
}