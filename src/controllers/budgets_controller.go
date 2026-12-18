package controllers

import (
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/utils"
)

type BudgetController struct {
}

func NewBudgetController() *BudgetController {
	return &BudgetController{}
}

func (h *BudgetController) Index(c *latte.Ctx) error {
	isActive := c.Path()
	return c.Render("pages/budgets", latte.M{
		"title":    "Orçamentos | Konta",
		"isActive": isActive,
		"data":     c.Get("user"),
		"avatar":   c.Get("avatar"),
		"now":      utils.FormatDate(time.Now()),
	})
}
