package middlewares

import (
	"database/sql"
	"errors"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/models"
)

func AuthMiddleware(db *sql.DB) latte.HandlerFunc {
	return func(c *latte.Ctx) error {
		id := c.Session().GetString("user_id")

		if id == "" {
			return c.Redirect("/", 302)
		}

		var user models.User

		err := db.QueryRowContext(c.Context(), "SELECT id, name, email FROM users WHERE id = ?", id).Scan(&user.ID, &user.Name, &user.Email)

		if errors.Is(err, sql.ErrNoRows) {
			c.Session().Destroy()
			return c.Redirect("/", 302)
		}

		if err != nil {
			return c.Status(500).JSON(latte.M{"message": "Erro interno"})
		}

		c.Set("user", user)
		return c.Next()
	}
}
