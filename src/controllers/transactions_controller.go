package controllers

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/models"
	"github.com/claudiovictorsd/konta/src/utils"
)

type TransitionController struct {
	Db *sql.DB
}

type TransitionTransactionView struct {
	ID              int64
	Description     string
	CategoryID      int64
	CategoryName    string
	AccountName     string
	Type            string
	Amount          float64
	AmountFormatted string
	DateFormatted   string
	DateISO         string
	SearchText      string
}

func NewTransitionController(database *sql.DB) *TransitionController {
	return &TransitionController{Db: database}
}

func (h *TransitionController) Index(c *latte.Ctx) error {
	isActive := c.Path()
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Status(401).JSON(latte.M{
			"status":  "error",
			"message": "Sessão expirada.",
		})
	}

	categories, err := utils.LoadCategories(h.Db, c.Context())
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar as categorias.",
		})
	}

	accounts, err := h.loadUserAccounts(c, userID)
	if err != nil {
		fmt.Println("accounts load error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar as contas.",
		})
	}
	transactions, err := h.loadTransactions(c, userID)
	if err != nil {
		fmt.Println("transactions load error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar as movimentações.",
		})
	}

	return c.Render("pages/transactions", latte.M{
		"title":              "Movimentações | Konta",
		"isActive":           isActive,
		"data":               c.Get("user"),
		"avatar":             c.Get("avatar"),
		"now":                utils.FormatDate(time.Now()),
		"categories":         categories,
		"accounts":           accounts,
		"transactions":       transactions,
		"currency":           c.Get("currency"),
		"inAppNotifications": c.Get("inAppNotifications"),
		"notifications":      c.Get("notifications"),
	})
}

func (h *TransitionController) Store(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Status(401).JSON(latte.M{
			"status":  "error",
			"message": "Sessão expirada.",
		})
	}

	transactionType := strings.TrimSpace(c.Form("type", ""))
	amountText := strings.TrimSpace(c.Form("amount", ""))
	categoryIDText := strings.TrimSpace(c.Form("category", ""))
	description := strings.TrimSpace(c.Form("description", ""))
	dateText := strings.TrimSpace(c.Form("date", ""))
	accountIDText := strings.TrimSpace(c.Form("account_id", ""))
	accountFallback := strings.TrimSpace(c.Form("account", ""))

	if transactionType != "expense" && transactionType != "income" {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Tipo de movimentação inválido.",
		})
	}

	amount, err := parseMoneyInput(amountText)
	if err != nil || amount <= 0 {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Introduza um valor válido.",
		})
	}

	transactionDate, err := time.Parse("2006-01-02", dateText)
	if err != nil {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Seleccione uma data válida.",
		})
	}

	categoryID, err := strconv.ParseInt(categoryIDText, 10, 64)
	if err != nil || categoryID <= 0 {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Categoria inválida.",
		})
	}

	var validCategoryID int64
	err = h.Db.QueryRowContext(
		c.Context(),
		"SELECT id FROM categories WHERE id = ? AND type = ? LIMIT 1",
		categoryID, transactionType,
	).Scan(&validCategoryID)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Categoria não encontrada.",
		})
	}
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível validar a categoria.",
		})
	}

	accountID, err := h.resolveAccountID(c, userID, accountIDText, accountFallback)
	if err != nil {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Seleccione uma conta válida.",
		})
	}

	tx, err := h.Db.BeginTx(c.Context(), nil)
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível iniciar a transação.",
		})
	}
	defer tx.Rollback()

	var currentBalance float64
	err = tx.QueryRowContext(
		c.Context(),
		`SELECT current_balance
		 FROM accounts
		 WHERE id = ? AND user_id = ? AND is_active = 1
		 FOR UPDATE`,
		accountID, userID,
	).Scan(&currentBalance)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Status(404).JSON(latte.M{
			"status":  "error",
			"message": "Conta não encontrada ou inactiva.",
		})
	}
	if err != nil {
		fmt.Println("account lock error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível bloquear a conta.",
		})
	}

	delta := amount
	if transactionType == "expense" {
		delta = -amount
	}
	newBalance := currentBalance + delta

	res, err := tx.ExecContext(
		c.Context(),
		`INSERT INTO transactions (user_id, account_id, category_id, type, amount, transaction_date, description)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, accountID, validCategoryID, transactionType, amount, transactionDate.Format("2006-01-02"), description,
	)
	if err != nil {
		fmt.Println("transaction insert error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível guardar a movimentação.",
		})
	}

	_, err = tx.ExecContext(
		c.Context(),
		`UPDATE accounts
		 SET current_balance = ?
		 WHERE id = ? AND user_id = ?`,
		newBalance, accountID, userID,
	)
	if err != nil {
		fmt.Println("account balance update error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível actualizar o saldo da conta.",
		})
	}

	if err := tx.Commit(); err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível confirmar a movimentação.",
		})
	}

	txID, _ := res.LastInsertId()

	return c.JSON(latte.M{
		"status":          "success",
		"message":         "Movimentação registada com sucesso.",
		"id":              txID,
		"account_id":      accountID,
		"current_balance": utils.FormatKz(newBalance),
	})
}

func (h *TransitionController) resolveAccountID(c *latte.Ctx, userID int64, accountIDText, accountFallback string) (int64, error) {
	if accountIDText != "" {
		id, err := strconv.ParseInt(accountIDText, 10, 64)
		if err != nil || id <= 0 {
			return 0, errors.New("invalid account_id")
		}
		var exists int64
		err = h.Db.QueryRowContext(
			c.Context(),
			"SELECT id FROM accounts WHERE id = ? AND user_id = ? AND is_active = 1 LIMIT 1",
			id, userID,
		).Scan(&exists)
		if err != nil {
			return 0, err
		}
		return exists, nil
	}

	if accountFallback != "" {
		var id int64
		err := h.Db.QueryRowContext(
			c.Context(),
			"SELECT id FROM accounts WHERE name = ? AND user_id = ? AND is_active = 1 LIMIT 1",
			accountFallback, userID,
		).Scan(&id)
		if err != nil {
			return 0, err
		}
		return id, nil
	}

	return 0, errors.New("missing account")
}

func (h *TransitionController) loadUserAccounts(c *latte.Ctx, userID int64) ([]models.Account, error) {
	rows, err := h.Db.QueryContext(
		c.Context(),
		`SELECT id, user_id, name, COALESCE(institution, ''), account_type, opening_balance, current_balance, is_active
		 FROM accounts
		 WHERE user_id = ? AND is_active = 1
		 ORDER BY name ASC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.Account, 0)
	for rows.Next() {
		var acc models.Account
		if err := rows.Scan(
			&acc.ID, &acc.UserID, &acc.Name, &acc.Institution,
			&acc.AccountType, &acc.OpeningBalance, &acc.CurrentBalance, &acc.IsActive,
		); err != nil {
			return nil, err
		}
		list = append(list, acc)
	}
	return list, rows.Err()
}

func (h *TransitionController) loadTransactions(c *latte.Ctx, userID int64) ([]TransitionTransactionView, error) {
	rows, err := h.Db.QueryContext(
		c.Context(),
		`SELECT t.id,
		        COALESCE(t.description, ''),
		        COALESCE(t.category_id, 0),
		        COALESCE(cat.name, ''),
		        COALESCE(a.name, ''),
		        t.type,
		        t.amount,
		        t.transaction_date
		 FROM transactions t
		 LEFT JOIN categories cat ON cat.id = t.category_id
		 LEFT JOIN accounts a ON a.id = t.account_id
		 WHERE t.user_id = ?
		 ORDER BY t.transaction_date DESC, t.id DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]TransitionTransactionView, 0)
	for rows.Next() {
		var item TransitionTransactionView
		var transactionDate time.Time
		if err := rows.Scan(
			&item.ID,
			&item.Description,
			&item.CategoryID,
			&item.CategoryName,
			&item.AccountName,
			&item.Type,
			&item.Amount,
			&transactionDate,
		); err != nil {
			return nil, err
		}
		if strings.TrimSpace(item.Description) == "" {
			item.Description = item.CategoryName
			if item.Description == "" {
				item.Description = "Movimentação"
			}
		}
		item.AmountFormatted = utils.FormatSignedKz(item.Type, item.Amount)
		item.DateFormatted = transactionDate.Format("02/01/2006")
		item.DateISO = transactionDate.Format("2006-01-02")
		item.SearchText = strings.ToLower(strings.TrimSpace(item.Description + " " + item.CategoryName + " " + item.AccountName))
		transactions = append(transactions, item)
	}
	return transactions, rows.Err()
}

func isDecimalDotAmount(value string) bool {
	if !strings.Contains(value, ".") {
		return false
	}
	parts := strings.Split(value, ".")
	return len(parts) == 2 && len(parts[1]) >= 1 && len(parts[1]) <= 2
}
