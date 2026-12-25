package controllers

import (
	"database/sql"
	"fmt"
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

type ReportSeries struct {
	Label            string
	ShortLabel       string
	IsCurrent        bool
	Income           float64
	Expense          float64
	IncomeFormatted  string
	ExpenseFormatted string
	IncomeHeight     float64
	ExpenseHeight    float64
}

type ReportCategoryBreakdown struct {
	Name             string
	Amount           float64
	AmountFormatted  string
	PercentFormatted string
	Percent          float64
	DashLength       float64
	DashOffset       float64
	BadgeClass       string
	Color            string
}

type TrendPoint struct {
	X      float64
	Y      float64
	Active bool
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
	series, trendLabels, trendPath, trendArea, trendPoints, categoryBreakdown := h.loadReportCharts(c, userID, now)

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
		"series":             series,
		"trendLabels":        trendLabels,
		"trendPath":          trendPath,
		"trendArea":          trendArea,
		"trendPoints":        trendPoints,
		"categoryBreakdown":  categoryBreakdown,
		"currency":           c.Get("currency"),
		"inAppNotifications": c.Get("inAppNotifications"),
		"notifications":      c.Get("notifications"),
	})
}

func (h *ReportsController) loadReportCharts(c *latte.Ctx, userID int64, now time.Time) ([]ReportSeries, []string, string, string, []TrendPoint, []ReportCategoryBreakdown) {
	series := make([]ReportSeries, 0, 6)
	trendLabels := make([]string, 0, 6)
	expenses := make([]float64, 0, 6)
	maxValue := 0.0
	monthNames := []string{"Jan", "Fev", "Mar", "Abr", "Mai", "Jun", "Jul", "Ago", "Set", "Out", "Nov", "Dez"}

	for i := 5; i >= 0; i-- {
		currentMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		start := currentMonth.AddDate(0, -(i), 0)
		end := start.AddDate(0, 1, 0)
		var income, expense float64
		_ = h.Db.QueryRowContext(c.Context(),
			`SELECT
			 COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0),
			 COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0)
			 FROM transactions
			 WHERE user_id = ? AND transaction_date >= ? AND transaction_date < ?`,
			userID, start.Format("2006-01-02"), end.Format("2006-01-02"),
		).Scan(&income, &expense)
		monthValue := monthNames[int(start.Month())-1]
		item := ReportSeries{
			Label:            monthValue + " " + fmt.Sprintf("%d", start.Year()),
			ShortLabel:       monthValue,
			IsCurrent:        i == 0,
			Income:           income,
			Expense:          expense,
			IncomeFormatted:  utils.FormatKz(income),
			ExpenseFormatted: utils.FormatKz(expense),
		}
		series = append(series, item)
		trendLabels = append(trendLabels, fmt.Sprintf("%s · %s", monthValue, utils.FormatKz(expense)))
		expenses = append(expenses, expense)
		if income > maxValue {
			maxValue = income
		}
		if expense > maxValue {
			maxValue = expense
		}
	}
	for i := range series {
		if maxValue > 0 {
			series[i].IncomeHeight = series[i].Income / maxValue * 100
			series[i].ExpenseHeight = series[i].Expense / maxValue * 100
		}
	}

	maxExpense := 0.0
	for _, value := range expenses {
		if value > maxExpense {
			maxExpense = value
		}
	}
	points := make([]TrendPoint, 0, 6)
	xs := []float64{40, 164, 288, 412, 536, 640}
	for i, expense := range expenses {
		y := 155.0
		if maxExpense > 0 {
			y = 155 - (expense/maxExpense)*120
		}
		points = append(points, TrendPoint{X: xs[i], Y: y, Active: i == len(expenses)-1})
	}
	trendPath := fmt.Sprintf("M%.0f %.0f", points[0].X, points[0].Y)
	for i := 1; i < len(points); i++ {
		trendPath += fmt.Sprintf(" L%.0f %.0f", points[i].X, points[i].Y)
	}
	trendArea := trendPath + " L640 155 L40 155 Z"

	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	end := start.AddDate(0, 1, 0)
	rows, _ := h.Db.QueryContext(c.Context(),
		`SELECT COALESCE(c.name, 'Sem categoria'), COALESCE(SUM(t.amount), 0)
		 FROM transactions t LEFT JOIN categories c ON c.id = t.category_id
		 WHERE t.user_id = ? AND t.type = 'expense' AND t.transaction_date >= ? AND t.transaction_date < ?
		 GROUP BY c.id, c.name HAVING SUM(t.amount) > 0
		 ORDER BY SUM(t.amount) DESC`,
		userID, start.Format("2006-01-02"), end.Format("2006-01-02"))
	categories := make([]ReportCategoryBreakdown, 0)
	if rows != nil {
		defer rows.Close()
		total := 0.0
		for rows.Next() {
			var item ReportCategoryBreakdown
			if err := rows.Scan(&item.Name, &item.Amount); err != nil {
				continue
			}
			item.AmountFormatted = utils.FormatKz(item.Amount)
			total += item.Amount
			categories = append(categories, item)
		}
		const circumference = 402.12
		offset := 0.0
		colors := []string{"#16865D", "#F59E0B", "#3B82F6", "#EF4444", "#8B5CF6", "#06B6D4"}
		for i := range categories {
			categories[i].Percent = 0
			if total > 0 {
				categories[i].Percent = categories[i].Amount / total * 100
			}
			categories[i].PercentFormatted = fmt.Sprintf("%.1f%%", categories[i].Percent)
			categories[i].DashLength = circumference * categories[i].Percent / 100
			categories[i].DashOffset = -offset
			categories[i].BadgeClass = categoryBadgeClass(categories[i].Name)
			categories[i].Color = colors[i%len(colors)]
			offset += categories[i].DashLength
		}
	}
	return series, trendLabels, trendPath, trendArea, points, categories
}
