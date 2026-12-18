package controllers

import (
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/utils"
)

type TransitionController struct {
}

func NewTransitionController() *TransitionController {
	return &TransitionController{}
}

func (h *TransitionController) Index(c *latte.Ctx) error {
	isActive := c.Path()
	return c.Render("pages/transactions", latte.M{
		"title":    "Movimentações | Konta",
		"isActive": isActive,
		"data":     c.Get("user"),
		"avatar":   c.Get("avatar"),
		"now":      utils.FormatDate(time.Now()),
	})
}
