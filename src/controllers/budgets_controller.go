package controllers

import latte "github.com/claudiovictors/lattego"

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
	})
}
