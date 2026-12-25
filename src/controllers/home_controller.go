package controllers

import (
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/models"
	"github.com/claudiovictorsd/konta/src/utils"
)

type HomeController struct {
	Db *sql.DB
}

type TransactionView struct {
	models.Transactions
	CategoryName  string
	AccountName   string
	FormattedDate string
	FormattedKz   string
}

type DashboardSummary struct {
	Balance           string
	BalanceRaw        string
	MonthlyIncome     string
	MonthlyExpense    string
	BalanceTrend      string
	IncomeTrend       string
	ExpenseTrend      string
	BalanceTrendUp    bool
	IncomeTrendUp     bool
	ExpenseTrendUp    bool
	MonthExpenseTotal string
}

type CategoryBreakdown struct {
	Name             string
	Amount           float64
	AmountFormatted  string
	Percent          float64
	PercentFormatted string
	DashLength       float64
	DashOffset       float64
	BadgeClass       string
	Color            string
}

func NewHomeController(database *sql.DB) *HomeController {
	return &HomeController{Db: database}
}

func (h *HomeController) Index(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Redirect("/", 302)
	}

	// Load categories.
	categories, err := utils.LoadCategories(h.Db, c.Context())
	if err != nil {
		fmt.Println("[DASHBOARD] categories error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar as categorias.",
		})
	}

	// Load accounts.
	accounts, err := h.loadAccountsSummary(c, userID)
	if err != nil {
		fmt.Println("[DASHBOARD] accounts error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar as contas.",
		})
	}

	// Load recent transactions.
	transactions, err := h.loadRecentTransactions(c, userID, 10)
	if err != nil {
		fmt.Println("[DASHBOARD] transactions error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar as transações.",
		})
	}

	// Calculate dashboard summary.
	summary, err := h.loadDashboardSummary(c, userID)
	if err != nil {
		fmt.Println("[DASHBOARD] summary error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível calcular os totais.",
		})
	}

	// Load category breakdown.
	categoryBreakdown, err := h.loadCategoryBreakdown(c, userID)
	if err != nil {
		fmt.Println("[DASHBOARD] category breakdown error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível calcular despesas por categoria.",
		})
	}

	return c.Render("pages/index", latte.M{
		"title":              "Início | Gestor de Finanças",
		"isActive":           c.Path(),
		"data":               c.Get("user"),
		"avatar":             c.Get("avatar"),
		"now":                utils.FormatDate(time.Now()),
		"greeting":           utils.Greeting(),
		"categories":         categories,
		"accounts":           accounts,
		"transactions":       transactions,
		"summary":            summary,
		"categoryBreakdown":  categoryBreakdown,
		"currency":           c.Get("currency"),
		"inAppNotifications": c.Get("inAppNotifications"),
		"notifications":      c.Get("notifications"),
	})
}

func (h *HomeController) loadAccountsSummary(
	c *latte.Ctx,
	userID int64,
) ([]AccountView, error) {
	rows, err := h.Db.QueryContext(
		c.Context(),
		`SELECT
			id,
			user_id,
			name,
			COALESCE(institution, ''),
			account_type,
			opening_balance,
			current_balance,
			is_active
		FROM accounts
		WHERE user_id = ? AND is_active = 1
		ORDER BY current_balance DESC, name ASC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]AccountView, 0)

	for rows.Next() {
		var acc models.Account

		if err := rows.Scan(
			&acc.ID,
			&acc.UserID,
			&acc.Name,
			&acc.Institution,
			&acc.AccountType,
			&acc.OpeningBalance,
			&acc.CurrentBalance,
			&acc.IsActive,
		); err != nil {
			return nil, err
		}

		list = append(list, AccountView{
			Account:                 acc,
			OpeningBalanceFormatted: utils.FormatKz(acc.OpeningBalance),
			CurrentBalanceFormatted: utils.FormatKz(acc.CurrentBalance),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func (h *HomeController) loadRecentTransactions(
	c *latte.Ctx,
	userID int64,
	limit int,
) ([]TransactionView, error) {
	rows, err := h.Db.QueryContext(
		c.Context(),
		`SELECT
			t.id,
			t.user_id,
			COALESCE(t.category_id, 0),
			COALESCE(c.name, 'Sem categoria'),
			COALESCE(a.name, 'Sem conta'),
			t.type,
			t.amount,
			t.transaction_date,
			COALESCE(t.description, ''),
			t.created_at,
			t.updated_at
		FROM transactions t
		LEFT JOIN categories c ON c.id = t.category_id
		LEFT JOIN accounts a ON a.id = t.account_id
		WHERE t.user_id = ?
		ORDER BY t.transaction_date DESC, t.id DESC
		LIMIT ?`,
		userID,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]TransactionView, 0)

	for rows.Next() {
		var tx models.Transactions
		var catName, accName string

		if err := rows.Scan(
			&tx.ID,
			&tx.UserId,
			&tx.Category_id,
			&catName,
			&accName,
			&tx.Type,
			&tx.Amount,
			&tx.TransitionDate,
			&tx.Description,
			&tx.Created_at,
			&tx.Updated_at,
		); err != nil {
			return nil, err
		}

		list = append(list, TransactionView{
			Transactions:  tx,
			CategoryName:  catName,
			AccountName:   accName,
			FormattedDate: utils.FormatDateBR(tx.TransitionDate),
			FormattedKz:   utils.FormatSignedKz(tx.Type, tx.Amount),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func (h *HomeController) loadDashboardSummary(
	c *latte.Ctx,
	userID int64,
) (DashboardSummary, error) {
	now := time.Now()

	currStart := time.Date(
		now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location(),
	)
	nextStart := currStart.AddDate(0, 1, 0)
	prevStart := currStart.AddDate(0, -1, 0)

	var balance float64

	err := h.Db.QueryRowContext(
		c.Context(),
		`SELECT COALESCE(SUM(current_balance), 0)
		FROM accounts
		WHERE user_id = ? AND is_active = 1`,
		userID,
	).Scan(&balance)

	if err != nil {
		return DashboardSummary{}, err
	}

	var currIncome, prevIncome float64
	var currExpense, prevExpense float64
	var currNet, prevNet float64

	err = h.Db.QueryRowContext(
		c.Context(),
		`SELECT
			COALESCE(SUM(CASE
				WHEN type = 'income'
				AND transaction_date >= ?
				AND transaction_date < ?
				THEN amount ELSE 0 END), 0),

			COALESCE(SUM(CASE
				WHEN type = 'income'
				AND transaction_date >= ?
				AND transaction_date < ?
				THEN amount ELSE 0 END), 0),

			COALESCE(SUM(CASE
				WHEN type = 'expense'
				AND transaction_date >= ?
				AND transaction_date < ?
				THEN amount ELSE 0 END), 0),

			COALESCE(SUM(CASE
				WHEN type = 'expense'
				AND transaction_date >= ?
				AND transaction_date < ?
				THEN amount ELSE 0 END), 0),

			COALESCE(SUM(CASE
				WHEN transaction_date >= ?
				AND transaction_date < ?
				THEN CASE
					WHEN type = 'income' THEN amount
					ELSE -amount
				END
				ELSE 0 END), 0),

			COALESCE(SUM(CASE
				WHEN transaction_date >= ?
				AND transaction_date < ?
				THEN CASE
					WHEN type = 'income' THEN amount
					ELSE -amount
				END
				ELSE 0 END), 0)

		FROM transactions
		WHERE user_id = ?`,
		currStart.Format("2006-01-02"),
		nextStart.Format("2006-01-02"),
		prevStart.Format("2006-01-02"),
		currStart.Format("2006-01-02"),
		currStart.Format("2006-01-02"),
		nextStart.Format("2006-01-02"),
		prevStart.Format("2006-01-02"),
		currStart.Format("2006-01-02"),
		currStart.Format("2006-01-02"),
		nextStart.Format("2006-01-02"),
		prevStart.Format("2006-01-02"),
		currStart.Format("2006-01-02"),
		userID,
	).Scan(
		&currIncome,
		&prevIncome,
		&currExpense,
		&prevExpense,
		&currNet,
		&prevNet,
	)

	if err != nil {
		return DashboardSummary{}, err
	}

	balancePct := pctChange(prevNet, currNet)
	incomePct := pctChange(prevIncome, currIncome)
	expensePct := pctChange(prevExpense, currExpense)

	balanceFormatted := utils.FormatKz(balance)

	return DashboardSummary{
		Balance:           balanceFormatted,
		BalanceRaw:        balanceFormatted,
		MonthlyIncome:     utils.FormatKz(currIncome),
		MonthlyExpense:    utils.FormatKz(currExpense),
		BalanceTrend:      fmt.Sprintf("%.0f%%", balancePct),
		IncomeTrend:       fmt.Sprintf("%.0f%%", incomePct),
		ExpenseTrend:      fmt.Sprintf("%.0f%%", expensePct),
		BalanceTrendUp:    balancePct >= 0,
		IncomeTrendUp:     incomePct >= 0,
		ExpenseTrendUp:    expensePct <= 0,
		MonthExpenseTotal: utils.FormatKz(currExpense),
	}, nil
}

func pctChange(prev, curr float64) float64 {
	if prev == 0 {
		if curr == 0 {
			return 0
		}
		return 100
	}

	return math.Round(((curr - prev) / math.Abs(prev)) * 100)
}

func (h *HomeController) loadCategoryBreakdown(
	c *latte.Ctx,
	userID int64,
) ([]CategoryBreakdown, error) {
	now := time.Now()

	start := time.Date(
		now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location(),
	).Format("2006-01-02")

	end := time.Date(
		now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location(),
	).Format("2006-01-02")

	rows, err := h.Db.QueryContext(
		c.Context(),
		`SELECT
			COALESCE(c.name, 'Sem categoria'),
			COALESCE(SUM(t.amount), 0)
		FROM transactions t
		LEFT JOIN categories c ON c.id = t.category_id
		WHERE
			t.user_id = ?
			AND t.type = 'expense'
			AND t.transaction_date >= ?
			AND t.transaction_date < ?
		GROUP BY c.id, c.name
		HAVING SUM(t.amount) > 0
		ORDER BY SUM(t.amount) DESC`,
		userID,
		start,
		end,
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]CategoryBreakdown, 0)
	var total float64

	for rows.Next() {
		var item CategoryBreakdown

		if err := rows.Scan(&item.Name, &item.Amount); err != nil {
			return nil, err
		}

		total += item.Amount
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	const circumference = 402.12

	offset := 0.0

	colors := []string{
		"#16865D",
		"#F59E0B",
		"#3B82F6",
		"#EF4444",
		"#8B5CF6",
		"#06B6D4",
		"#EC4899",
	}

	for i := range items {
		if total > 0 {
			items[i].Percent = items[i].Amount / total * 100
		}

		items[i].PercentFormatted = fmt.Sprintf(
			"%.1f%%",
			items[i].Percent,
		)

		items[i].AmountFormatted = utils.FormatKz(items[i].Amount)

		items[i].DashLength = circumference * items[i].Percent / 100
		items[i].DashOffset = -offset
		items[i].BadgeClass = categoryBadgeClass(items[i].Name)
		items[i].Color = colors[i%len(colors)]

		offset += items[i].DashLength
	}

	return items, nil
}

func categoryBadgeClass(name string) string {
	switch strings.ToLower(name) {
	case "alimentação", "alimentacao":
		return "food"

	case "transporte":
		return "transport"

	case "habitação", "habitacao", "casa":
		return "home"

	case "saúde", "saude":
		return "health"

	default:
		return "others"
	}
}
