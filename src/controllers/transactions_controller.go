package controllers

import latte "github.com/claudiovictors/lattego"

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
	})
}
