package middlewares

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/models"
)

type Notification struct {
	Text string
	Time string
	Kind string
}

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
		avatar := "/uploads/default.jpeg"
		var profileAvatar string
		err = db.QueryRowContext(c.Context(), "SELECT avatar FROM profile WHERE user_id = ? ORDER BY id LIMIT 1", user.ID).Scan(&profileAvatar)
		if err == nil && profileAvatar != "" {
			avatar = profileAvatar
		} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return c.Status(500).JSON(latte.M{"message": "Erro interno"})
		}
		c.Set("avatar", avatar)
		currency := "USD"
		inAppNotifications := true
		_ = db.QueryRowContext(c.Context(),
			"SELECT currency, in_app_notifications FROM user_preferences WHERE user_id = ?", user.ID,
		).Scan(&currency, &inAppNotifications)
		c.Set("currency", currency)
		c.Set("inAppNotifications", inAppNotifications)
		c.Set("notifications", loadNotifications(db, c, int64(user.ID)))
		return c.Next()
	}
}

func loadNotifications(db *sql.DB, c *latte.Ctx, userID int64) []Notification {
	notifications := make([]Notification, 0)
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	end := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

	rows, err := db.QueryContext(c.Context(),
		`SELECT c.name, b.amount,
		        COALESCE((SELECT SUM(t.amount) FROM transactions t
		          WHERE t.user_id = b.user_id AND t.category_id = b.category_id
		            AND t.type = 'expense' AND t.transaction_date >= ? AND t.transaction_date < ?), 0)
		 FROM budgets b JOIN categories c ON c.id = b.category_id
		 WHERE b.user_id = ?`,
		start, end, userID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var name string
			var limit, spent float64
			if rows.Scan(&name, &limit, &spent) == nil && limit > 0 && spent/limit >= 0.8 {
				notifications = append(notifications, Notification{
					Text: fmt.Sprintf("Orçamento de %s atingiu %.0f%% do limite.", name, spent/limit*100),
					Time: "Este mês",
					Kind: "warning",
				})
			}
		}
	}

	var description, transactionType string
	var amount float64
	var date time.Time
	err = db.QueryRowContext(c.Context(),
		`SELECT COALESCE(description, ''), type, amount, transaction_date
		 FROM transactions WHERE user_id = ? ORDER BY transaction_date DESC, id DESC LIMIT 1`,
		userID,
	).Scan(&description, &transactionType, &amount, &date)
	if err == nil {
		if description == "" {
			description = "Movimentação"
		}
		notifications = append(notifications, Notification{
			Text: fmt.Sprintf("%s registada: %.2f.", description, amount),
			Time: date.Format("02/01/2006"),
			Kind: map[string]string{"income": "success", "expense": "info"}[transactionType],
		})
	}
	return notifications
}
