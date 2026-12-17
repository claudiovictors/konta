package controllers

import latte "github.com/claudiovictors/lattego"

type AuthController struct {
}

func NewAuthController() *AuthController {
	return &AuthController{}
}

func (a *AuthController) Index(c *latte.Ctx) error {
	return c.Render("auth/login", latte.M{"title": ""})
}

func (a *AuthController) Register(c *latte.Ctx) error {
	return c.Render("auth/register", latte.M{"title": ""})
}
