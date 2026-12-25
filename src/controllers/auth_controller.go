package controllers

import (
	"database/sql"
	"errors"
	"net/mail"
	"strconv"
	"strings"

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

// Index renders the login page.
func (a *AuthController) Index(c *latte.Ctx) error {
	return c.Render("auth/login", latte.M{"title": ""})
}

// Register renders the registration page.
func (a *AuthController) Register(c *latte.Ctx) error {
	return c.Render("auth/register", latte.M{"title": ""})
}

// Login authenticates a user and creates a session.
func (a *AuthController) Login(c *latte.Ctx) error {
	email := strings.TrimSpace(c.Form("email", ""))
	password := c.Form("password", "")

	if email == "" || password == "" {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Por favor, preencha todos os campos.",
		})
	}

	var user models.User

	err := a.Db.QueryRowContext(
		c.Context(),
		"SELECT id, password FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Password)

	if errors.Is(err, sql.ErrNoRows) {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "O e-mail ou a palavra-passe estão incorretos.",
		})
	}

	if err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível iniciar sessão. Tente novamente.",
		})
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	); err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "O e-mail ou a palavra-passe estão incorretos.",
		})
	}

	c.Session().Set("user_id", strconv.Itoa(user.ID))

	return c.JSON(latte.M{
		"status":   "success",
		"redirect": "/dashboard",
		"message":  "Sessão iniciada com sucesso!",
	})
}

// Store validates the submitted data and creates a new user account.
func (a *AuthController) Store(c *latte.Ctx) error {
	name := strings.TrimSpace(c.Form("name", ""))
	email := strings.TrimSpace(c.Form("email", ""))
	password := c.Form("password", "")

	if name == "" || email == "" || password == "" {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Por favor, preencha todos os campos.",
		})
	}

	address, err := mail.ParseAddress(email)

	if err != nil || address.Address != email {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Introduza um endereço de e-mail válido.",
		})
	}

	if len([]rune(password)) < 6 {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "A palavra-passe deve ter pelo menos 6 caracteres.",
		})
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível criar a sua conta. Tente novamente.",
		})
	}

	result, err := a.Db.ExecContext(
		c.Context(),
		"INSERT INTO users(name, email, password) VALUES(?, ?, ?)",
		name,
		email,
		hash,
	)

	if err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível criar a sua conta. Verifique os dados e tente novamente.",
		})
	}

	id, err := result.LastInsertId()

	if err != nil {
		return c.JSON(latte.M{
			"status":  "error",
			"message": "A conta foi criada, mas não foi possível iniciar a sessão.",
		})
	}

	c.Session().Set("user_id", strconv.Itoa(int(id)))

	return c.JSON(latte.M{
		"status":   "success",
		"redirect": "/dashboard",
		"message":  "A sua conta foi criada com sucesso!",
	})
}

// Logout destroys the current user session.
func (a *AuthController) Logout(c *latte.Ctx) error {
	c.Session().Destroy()

	return c.Redirect("/", 302)
}
