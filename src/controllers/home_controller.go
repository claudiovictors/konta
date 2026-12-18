package controllers

import (
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/utils"
)

type HomeController struct {
}

func NewHomeController() *HomeController {
	return &HomeController{}
}

func (h *HomeController) Index(c *latte.Ctx) error {
	isActive := c.Path()
	return c.Render("pages/index", latte.M{
		"title":    "Início | Gestor de Finanças",
		"isActive": isActive,
		"data":     c.Get("user"),
		"avatar":   c.Get("avatar"),
		"now":      utils.FormatDate(time.Now()),
		"greeting": utils.Greeting(),
	})
}
