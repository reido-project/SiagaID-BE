package modules

import (
	"api/modules/assistant"
	"api/modules/auth"
	"api/modules/facilities"

	"github.com/doug-martin/goqu/v9"
	"github.com/gofiber/fiber/v3"
)

func Register(app *fiber.App, db *goqu.Database) {
	auth.Register(app, db)
	facilities.Register(app, db)
	assistant.Register(app, db)
}
