package controllers

import (
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/utils"
)

type ReportsController struct {
}

func NewReportsController() *ReportsController {
	return &ReportsController{}
}

func (h *ReportsController) Index(c *latte.Ctx) error {
	isActive := c.Path()
	return c.Render("pages/reports", latte.M{
		"title":    "Relatórios | Konta",
		"isActive": isActive,
		"data":     c.Get("user"),
		"avatar":   c.Get("avatar"),
		"now":      utils.FormatDate(time.Now()),
	})
}
