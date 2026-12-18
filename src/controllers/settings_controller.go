package controllers

import (
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/utils"
)

type SettingsController struct {
}

func NewSettingsController() *SettingsController {
	return &SettingsController{}
}

func (h *SettingsController) Index(c *latte.Ctx) error {
	isActive := c.Path()

	return c.Render("pages/settings", latte.M{
		"title":    "Configurações | Konta",
		"isActive": isActive,
		"data":     c.Get("user"),
		"avatar":   c.Get("avatar"),
		"now":      utils.FormatDate(time.Now()),
	})
}
