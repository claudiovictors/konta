package controllers

import (
	"database/sql"
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/utils"
)

type SettingsController struct {
	Db *sql.DB
}

func NewSettingsController(database *sql.DB) *SettingsController {
	return &SettingsController{Db: database}
}

func (h *SettingsController) Index(c *latte.Ctx) error {
	categories, err := utils.LoadCategories(h.Db, c.Context())
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar as categorias."})
	}

	return c.Render("pages/settings", latte.M{
		"title":      "Configurações | Konta",
		"isActive":   c.Path(),
		"data":       c.Get("user"),
		"avatar":     c.Get("avatar"),
		"now":        utils.FormatDate(time.Now()),
		"categories": categories,
	})
}
