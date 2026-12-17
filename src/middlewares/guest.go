package middlewares

import latte "github.com/claudiovictors/lattego"

func GuestMiddleware() latte.HandlerFunc {
	return func(c *latte.Ctx) error {
		if c.Session().GetString("user_id") != "" {
			return c.Redirect("/dashboard", 302)
		}

		return c.Next()
	}
}
