package controllers

import (
	"database/sql"
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/utils"
)

type ReportsController struct {
	Db *sql.DB
}

type ReportSummary struct {
	IncomeFormatted    string
	IncomeCount        int
	ExpenseFormatted   string
	ActiveCategories   int
	SavingsFormatted   string
	SavingsPercent     int
	TopCategoryName    string
	TopCategoryAmount  string
	TopCategoryPercent int
	AvgMonthlyExpense  string
}

func NewReportsController(database *sql.DB) *ReportsController {
	return &ReportsController{Db: database}
}

func (h *ReportsController) Index(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Redirect("/", 302)
	}

	categories, err := utils.LoadCategories(h.Db, c.Context())
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar as categorias."})
	}

	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	nextMonthStart := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")

	var income, expense float64
	var incomeCount, activeCats int
	_ = h.Db.QueryRowContext(
		c.Context(),
		`SELECT
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'income' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0),
			COUNT(DISTINCT CASE WHEN type = 'expense' THEN category_id END)
		 FROM transactions
		 WHERE user_id = ? AND transaction_date >= ? AND transaction_date < ?`,
		userID, monthStart, nextMonthStart,
	).Scan(&income, &incomeCount, &expense, &activeCats)

	savings := income - expense
	savingsPct := 0
	if income > 0 {
		savingsPct = int((savings / income) * 100)
	}

	var topName string
	var topAmount float64
	_ = h.Db.QueryRowContext(
		c.Context(),
		`SELECT COALESCE(c.name, 'Sem categoria'), COALESCE(SUM(t.amount), 0)
		 FROM transactions t
		 LEFT JOIN categories c ON c.id = t.category_id
		 WHERE t.user_id = ? AND t.type = 'expense' AND t.transaction_date >= ? AND t.transaction_date < ?
		 GROUP BY t.category_id, c.name
		 ORDER BY SUM(t.amount) DESC
		 LIMIT 1`,
		userID, monthStart, nextMonthStart,
	).Scan(&topName, &topAmount)

	topPct := 0
	if expense > 0 && topAmount > 0 {
		topPct = int((topAmount / expense) * 100)
	}
	if topName == "" {
		topName = "Sem despesas"
	}

	return c.Render("pages/reports", latte.M{
		"title":      "Relatórios | Konta",
		"isActive":   c.Path(),
		"data":       c.Get("user"),
		"avatar":     c.Get("avatar"),
		"now":        utils.FormatDate(now),
		"categories": categories,
		"report": ReportSummary{
			IncomeFormatted:    utils.FormatKz(income),
			IncomeCount:        incomeCount,
			ExpenseFormatted:   utils.FormatKz(expense),
			ActiveCategories:   activeCats,
			SavingsFormatted:   utils.FormatKz(savings),
			SavingsPercent:     savingsPct,
			TopCategoryName:    topName,
			TopCategoryAmount:  utils.FormatKz(topAmount),
			TopCategoryPercent: topPct,
			AvgMonthlyExpense:  utils.FormatKz(expense),
		},
	})
}
