package controllers

import latte "github.com/claudiovictors/lattego"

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
	})
}
