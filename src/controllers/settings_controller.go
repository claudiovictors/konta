package controllers

import (
	"database/sql"
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/utils"
	"golang.org/x/crypto/bcrypt"
)

type SettingsController struct {
	Db *sql.DB
}

type UserPreferences struct {
	Currency           string
	Language           string
	DateFormat         string
	InAppNotifications bool
	EmailNotifications bool
}

func NewSettingsController(database *sql.DB) *SettingsController {
	return &SettingsController{Db: database}
}

func (h *SettingsController) Index(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Redirect("/", 302)
	}
	if err := h.ensurePreferencesTable(c); err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível preparar as preferências."})
	}
	preferences, err := h.loadPreferences(c, userID)
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar as preferências."})
	}
	categories, err := utils.LoadCategories(h.Db, c.Context())
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar as categorias."})
	}

	return c.Render("pages/settings", latte.M{
		"title":              "Configurações | Konta",
		"isActive":           c.Path(),
		"data":               c.Get("user"),
		"avatar":             c.Get("avatar"),
		"now":                utils.FormatDate(time.Now()),
		"categories":         categories,
		"preferences":        preferences,
		"currency":           c.Get("currency"),
		"inAppNotifications": c.Get("inAppNotifications"),
		"notifications":      c.Get("notifications"),
	})
}

func (h *SettingsController) ensurePreferencesTable(c *latte.Ctx) error {
	_, err := h.Db.ExecContext(c.Context(), `CREATE TABLE IF NOT EXISTS user_preferences (
		user_id BIGINT UNSIGNED PRIMARY KEY,
		currency VARCHAR(10) NOT NULL DEFAULT 'USD',
		language VARCHAR(10) NOT NULL DEFAULT 'en',
		date_format VARCHAR(20) NOT NULL DEFAULT 'YYYY-MM-DD',
		in_app_notifications TINYINT(1) NOT NULL DEFAULT 1,
		email_notifications TINYINT(1) NOT NULL DEFAULT 0,
		CONSTRAINT fk_user_preferences_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci`)
	if err != nil {
		return err
	}
	_, _ = h.Db.ExecContext(c.Context(), "ALTER TABLE user_preferences ADD COLUMN in_app_notifications TINYINT(1) NOT NULL DEFAULT 1")
	_, _ = h.Db.ExecContext(c.Context(), "ALTER TABLE user_preferences ADD COLUMN email_notifications TINYINT(1) NOT NULL DEFAULT 0")
	return nil
}

func (h *SettingsController) loadPreferences(c *latte.Ctx, userID int64) (UserPreferences, error) {
	preferences := UserPreferences{Currency: "USD", Language: "en", DateFormat: "YYYY-MM-DD", InAppNotifications: true}
	err := h.Db.QueryRowContext(c.Context(),
		"SELECT currency, language, date_format, in_app_notifications, email_notifications FROM user_preferences WHERE user_id = ?",
		userID,
	).Scan(&preferences.Currency, &preferences.Language, &preferences.DateFormat, &preferences.InAppNotifications, &preferences.EmailNotifications)
	if err == sql.ErrNoRows {
		return preferences, nil
	}
	return preferences, err
}

func (h *SettingsController) UpdatePreferences(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Status(401).JSON(latte.M{"status": "error", "message": "Sessão expirada."})
	}
	if err := h.ensurePreferencesTable(c); err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível preparar as preferências."})
	}
	currency := c.Form("currency", "USD")
	language := c.Form("language", "en")
	dateFormat := c.Form("date_format", "YYYY-MM-DD")
	inAppNotifications := c.Form("in_app_notifications", "1") == "1"
	emailNotifications := c.Form("email_notifications", "1") == "1"
	_, err = h.Db.ExecContext(c.Context(),
		`INSERT INTO user_preferences (user_id, currency, language, date_format, in_app_notifications, email_notifications)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE currency = VALUES(currency), language = VALUES(language), date_format = VALUES(date_format),
		 in_app_notifications = VALUES(in_app_notifications), email_notifications = VALUES(email_notifications)`,
		userID, currency, language, dateFormat, inAppNotifications, emailNotifications)
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível guardar as preferências."})
	}
	return c.JSON(latte.M{"status": "success", "message": "Preferências actualizadas."})
}

func (h *SettingsController) UpdatePassword(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Status(401).JSON(latte.M{"status": "error", "message": "Sessão expirada."})
	}
	currentPassword := c.Form("current_password", "")
	newPassword := c.Form("new_password", "")
	if len([]rune(newPassword)) < 8 {
		return c.Status(422).JSON(latte.M{"status": "error", "message": "A nova palavra-passe deve ter pelo menos 8 caracteres."})
	}
	var hashedPassword string
	err = h.Db.QueryRowContext(c.Context(), "SELECT password FROM users WHERE id = ?", userID).Scan(&hashedPassword)
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível validar a conta."})
	}
	if bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(currentPassword)) != nil {
		return c.Status(422).JSON(latte.M{"status": "error", "message": "A palavra-passe actual está incorrecta."})
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível actualizar a palavra-passe."})
	}
	if _, err = h.Db.ExecContext(c.Context(), "UPDATE users SET password = ? WHERE id = ?", hash, userID); err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível actualizar a palavra-passe."})
	}
	return c.JSON(latte.M{"status": "success", "message": "Palavra-passe actualizada com sucesso."})
}
