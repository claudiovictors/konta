package controllers

import latte "github.com/claudiovictors/lattego"

type HomeController struct {
}

func NewHomeController() *HomeController {
	return &HomeController{}
}

func (h *HomeController) Index(c *latte.Ctx) error {
	isActive := c.Path()
	return c.Render("pages/index", latte.M{
		"title":    "Início | Konta — Gestor de Finanças",
		"isActive": isActive,
	})
}
