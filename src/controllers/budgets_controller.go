package controllers

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/utils"
)

type BudgetController struct {
	Db *sql.DB
}

type BudgetSummary struct {
	TotalBudgetFormatted string
	TotalSpentFormatted  string
	RemainingFormatted   string
	UsedPercent          int
}

type BudgetView struct {
	CategoryName       string
	LimitFormatted     string
	SpentFormatted     string
	RemainingFormatted string
	ExceededFormatted  string
	UsedPercent        int
	ProgressWidth      int
	Remaining          float64
	IsExceeded         bool
	LimitRaw           float64
	SpentRaw           float64
}

func NewBudgetController(database *sql.DB) *BudgetController {
	return &BudgetController{Db: database}
}

func (h *BudgetController) Index(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Redirect("/", 302)
	}
	if err := h.ensureTable(c); err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível preparar os orçamentos."})
	}
	categories, err := utils.LoadCategories(h.Db, c.Context())
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar as categorias."})
	}
	budgets, err := h.loadBudgets(c, userID)
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar os orçamentos."})
	}

	var totalLimit, totalSpent float64
	for _, budget := range budgets {
		totalLimit += budget.LimitRaw
		totalSpent += budget.SpentRaw
	}
	remaining := totalLimit - totalSpent
	usedPercent := 0
	if totalLimit > 0 {
		usedPercent = int(totalSpent / totalLimit * 100)
	}

	return c.Render("pages/budgets", latte.M{
		"title":      "Orçamentos | Konta",
		"isActive":   c.Path(),
		"data":       c.Get("user"),
		"avatar":     c.Get("avatar"),
		"now":        utils.FormatDate(time.Now()),
		"categories": categories,
		"budgets":    budgets,
		"summary": BudgetSummary{
			TotalBudgetFormatted: utils.FormatKz(totalLimit),
			TotalSpentFormatted:  utils.FormatKz(totalSpent),
			RemainingFormatted:   utils.FormatKz(remaining),
			UsedPercent:          usedPercent,
		},
		"currency":           c.Get("currency"),
		"inAppNotifications": c.Get("inAppNotifications"),
		"notifications":      c.Get("notifications"),
	})
}

func (h *BudgetController) ensureTable(c *latte.Ctx) error {
	_, err := h.Db.ExecContext(c.Context(), `CREATE TABLE IF NOT EXISTS budgets (
		id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		user_id BIGINT UNSIGNED NOT NULL,
		category_id BIGINT UNSIGNED NOT NULL,
		amount DECIMAL(15,2) NOT NULL DEFAULT 0.00,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uq_budgets_user_category (user_id, category_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci`)
	return err
}

func (h *BudgetController) Store(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Status(401).JSON(latte.M{"status": "error", "message": "Sessão expirada."})
	}
	if err := h.ensureTable(c); err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível preparar os orçamentos."})
	}
	categoryID, err := strconv.ParseInt(strings.TrimSpace(c.Form("category_id", "")), 10, 64)
	if err != nil || categoryID <= 0 {
		return c.Status(422).JSON(latte.M{"status": "error", "message": "Seleccione uma categoria válida."})
	}
	amount, err := parseMoneyInput(strings.TrimSpace(c.Form("amount", "")))
	if err != nil || amount <= 0 {
		return c.Status(422).JSON(latte.M{"status": "error", "message": "Introduza um limite válido."})
	}
	var categoryType string
	err = h.Db.QueryRowContext(c.Context(), "SELECT type FROM categories WHERE id = ?", categoryID).Scan(&categoryType)
	if errors.Is(err, sql.ErrNoRows) || categoryType != "expense" {
		return c.Status(422).JSON(latte.M{"status": "error", "message": "Seleccione uma categoria de despesa válida."})
	}
	_, err = h.Db.ExecContext(c.Context(),
		`INSERT INTO budgets (user_id, category_id, amount)
		 VALUES (?, ?, ?)
		 ON DUPLICATE KEY UPDATE amount = VALUES(amount)`,
		userID, categoryID, amount)
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível guardar o orçamento."})
	}
	return c.JSON(latte.M{"status": "success", "message": "Orçamento guardado com sucesso."})
}

func (h *BudgetController) loadBudgets(c *latte.Ctx, userID int64) ([]BudgetView, error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	end := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	rows, err := h.Db.QueryContext(c.Context(),
		`SELECT c.name, b.amount,
		        COALESCE((SELECT SUM(t.amount) FROM transactions t
		          WHERE t.user_id = b.user_id AND t.category_id = b.category_id
		            AND t.type = 'expense' AND t.transaction_date >= ? AND t.transaction_date < ?), 0)
		 FROM budgets b
		 JOIN categories c ON c.id = b.category_id
		 WHERE b.user_id = ?
		 ORDER BY c.name`,
		start, end, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	budgets := make([]BudgetView, 0)
	for rows.Next() {
		var name string
		var limit, spent float64
		if err := rows.Scan(&name, &limit, &spent); err != nil {
			return nil, err
		}
		remaining := limit - spent
		used := 0
		progress := 0
		if limit > 0 {
			used = int(spent / limit * 100)
			progress = used
			if progress > 100 {
				progress = 100
			}
		}
		budgets = append(budgets, BudgetView{
			CategoryName:       name,
			LimitFormatted:     utils.FormatKz(limit),
			SpentFormatted:     utils.FormatKz(spent),
			RemainingFormatted: utils.FormatKz(remaining),
			ExceededFormatted:  utils.FormatKz(-remaining),
			UsedPercent:        used,
			ProgressWidth:      progress,
			Remaining:          remaining,
			IsExceeded:         remaining < 0,
			LimitRaw:           limit,
			SpentRaw:           spent,
		})
	}
	return budgets, rows.Err()
}
