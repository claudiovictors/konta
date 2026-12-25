package controllers

import (
	"database/sql"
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

func NewBudgetController(database *sql.DB) *BudgetController {
	return &BudgetController{Db: database}
}

func (h *BudgetController) Index(c *latte.Ctx) error {
	categories, err := utils.LoadCategories(h.Db, c.Context())
	if err != nil {
		return c.Status(500).JSON(latte.M{"status": "error", "message": "Não foi possível carregar as categorias."})
	}

	return c.Render("pages/budgets", latte.M{
		"title":      "Orçamentos | Konta",
		"isActive":   c.Path(),
		"data":       c.Get("user"),
		"avatar":     c.Get("avatar"),
		"now":        utils.FormatDate(time.Now()),
		"categories": categories,
		"summary": BudgetSummary{
			TotalBudgetFormatted: utils.FormatKz(0),
			TotalSpentFormatted:  utils.FormatKz(0),
			RemainingFormatted:   utils.FormatKz(0),
			UsedPercent:          0,
		},
	})
}
