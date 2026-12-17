package controllers

import (
	"database/sql"
	"errors"
	"net/mail"
	"strconv"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/models"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	Db *sql.DB
}

func NewAuthController(database *sql.DB) *AuthController {
	return &AuthController{Db: database}
}

func (a *AuthController) Index(c *latte.Ctx) error {
	return c.Render("auth/login", latte.M{"title": ""})
}

func (a *AuthController) Register(c *latte.Ctx) error {
	return c.Render("auth/register", latte.M{"title": ""})
}

func (a *AuthController) Login(c *latte.Ctx) error {
	email := c.Form("email", "")
	password := c.Form("password", "")

	if email == "" || password == "" {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Preencha os campos vázios!",
		})
	}

	var user models.User

	err := a.Db.QueryRowContext(c.Context(), "SELECT id, password FROM users WHERE email = ?", email).Scan(&user.ID, &user.Password)

	if errors.Is(err, sql.ErrNoRows) {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "E-mail ou senha incorretos",
		})
	}
	if err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Erro interno",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "E-mail ou senha incorretos",
		})
	}

	c.Session().Set("user_id", strconv.Itoa(user.ID))

	return c.JSON(latte.M{
		"status":   "success",
		"redirect": "/dashboard",
		"message":  "Login realizado com sucesso!",
	})
}

func (a *AuthController) Store(c *latte.Ctx) error {
	name := c.Form("name", "")
	email := c.Form("email", "")
	password := c.Form("password", "")

	if name == "" || email == "" || password == "" {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Preencha os campos vázios!",
		})
	}

	_, err := mail.ParseAddress(email)

	if err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Informe um e-mail válido!",
		})
	}

	if len(password) < 6 {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Informe uma senha forte com pelo menos 6 caracteres!",
		})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Ocorreu um erro ao fazer o hash!",
		})
	}

	result, err := a.Db.ExecContext(c.Context(), "INSERT INTO users(name, email, password) VALUES(?, ?, ?)", name, email, hash)

	if err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Ocorreu um erro ao inserir os dados!",
		})
	}

	id, err := result.LastInsertId()

	if err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Ocorreu um erro interno!",
		})
	}

	c.Session().Set("user_id", strconv.Itoa(int(id)))

	return c.JSON(latte.M{
		"status":   "success",
		"redirect": "/dashboard",
		"message":  "Hello, World",
	})
}
