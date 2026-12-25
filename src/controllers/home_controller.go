package controllers

import (
	"database/sql"
	"fmt"
	"math"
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

func NewHomeController(database *sql.DB) *HomeController {
	return &HomeController{Db: database}
}

func (h *HomeController) Index(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Redirect("/", 302)
	}

	categories, err := utils.LoadCategories(h.Db, c.Context())
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar as categorias."})
	}

	accounts, err := h.loadAccountsSummary(c, userID)
	if err != nil {
		fmt.Println("home accounts error:", err)
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar as contas."})
	}

	transactions, err := h.loadRecentTransactions(c, userID, 10)
	if err != nil {
		fmt.Println("home transactions error:", err)
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar as transações."})
	}

	summary, err := h.loadDashboardSummary(c, userID)
	if err != nil {
		fmt.Println("home summary error:", err)
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível calcular os totais."})
	}

	return c.Render("pages/index", latte.M{
		"title":        "Início | Gestor de Finanças",
		"isActive":     c.Path(),
		"data":         c.Get("user"),
		"avatar":       c.Get("avatar"),
		"now":          utils.FormatDate(time.Now()),
		"greeting":     utils.Greeting(),
		"categories":   categories,
		"accounts":     accounts,
		"transactions": transactions,
		"summary":      summary,
	})
}

func (h *HomeController) loadAccountsSummary(c *latte.Ctx, userID int64) ([]AccountView, error) {
	rows, err := h.Db.QueryContext(
		c.Context(),
		`SELECT id, user_id, name, COALESCE(institution, ''), account_type, opening_balance, current_balance, is_active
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
			&acc.ID, &acc.UserID, &acc.Name, &acc.Institution,
			&acc.AccountType, &acc.OpeningBalance, &acc.CurrentBalance, &acc.IsActive,
		); err != nil {
			return nil, err
		}
		list = append(list, AccountView{
			Account:                 acc,
			OpeningBalanceFormatted: utils.FormatKz(acc.OpeningBalance),
			CurrentBalanceFormatted: utils.FormatKz(acc.CurrentBalance),
		})
	}
	return list, rows.Err()
}

func (h *HomeController) loadRecentTransactions(c *latte.Ctx, userID int64, limit int) ([]TransactionView, error) {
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
		userID, limit,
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
			&tx.ID, &tx.UserId, &tx.Category_id, &catName, &accName,
			&tx.Type, &tx.Amount, &tx.TransitionDate, &tx.Description,
			&tx.Created_at, &tx.Updated_at,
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
	return list, rows.Err()
}

func (h *HomeController) loadDashboardSummary(c *latte.Ctx, userID int64) (DashboardSummary, error) {
	now := time.Now()
	currStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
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

	var currIncome, prevIncome, currExpense, prevExpense, currNet, prevNet float64
	err = h.Db.QueryRowContext(
		c.Context(),
		`SELECT
			COALESCE(SUM(CASE WHEN type = 'income' AND transaction_date >= ? AND transaction_date < ? THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'income' AND transaction_date >= ? AND transaction_date < ? THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' AND transaction_date >= ? AND transaction_date < ? THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' AND transaction_date >= ? AND transaction_date < ? THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN transaction_date >= ? AND transaction_date < ? THEN (CASE WHEN type = 'income' THEN amount ELSE -amount END) ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN transaction_date >= ? AND transaction_date < ? THEN (CASE WHEN type = 'income' THEN amount ELSE -amount END) ELSE 0 END), 0)
		FROM transactions
		WHERE user_id = ?`,
		currStart.Format("2006-01-02"), nextStart.Format("2006-01-02"),
		prevStart.Format("2006-01-02"), currStart.Format("2006-01-02"),
		currStart.Format("2006-01-02"), nextStart.Format("2006-01-02"),
		prevStart.Format("2006-01-02"), currStart.Format("2006-01-02"),
		currStart.Format("2006-01-02"), nextStart.Format("2006-01-02"),
		prevStart.Format("2006-01-02"), currStart.Format("2006-01-02"),
		userID,
	).Scan(&currIncome, &prevIncome, &currExpense, &prevExpense, &currNet, &prevNet)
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
