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
	"github.com/go-sql-driver/mysql"
)

type AccountsController struct {
	Db *sql.DB
}

type AccountView struct {
	models.Account
	OpeningBalanceFormatted string
	CurrentBalanceFormatted string
	MonthlyIncomeFormatted  string
	MonthlyExpenseFormatted string
	AccountTypeLabel        string
	DistributionPercent     string
}

type RecentAccountTransaction struct {
	AccountName string
	Description string
	Type        string
	Amount      string
	Date        string
}

func NewAccountsController(database *sql.DB) *AccountsController {
	return &AccountsController{Db: database}
}

// Index renders the accounts management page with balances per bank.
func (a *AccountsController) Index(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Status(401).JSON(latte.M{
			"status":  "error",
			"message": "Sessão expirada.",
		})
	}

	categories, err := utils.LoadCategories(a.Db, c.Context())
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar as categorias.",
		})
	}

	rows, err := a.Db.QueryContext(
		c.Context(),
		`SELECT
			id,
			user_id,
			name,
			COALESCE(institution, ''),
			account_type,
			opening_balance,
			current_balance,
			is_active,
			created_at,
			updated_at
		FROM accounts
		WHERE user_id = ?
		ORDER BY is_active DESC, name ASC`,
		userID,
	)
	if err != nil {
		fmt.Println("accounts query error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar as contas.",
		})
	}
	defer rows.Close()

	accounts := make([]AccountView, 0)
	var totalBalance float64
	var monthlyIncome float64
	var monthlyExpense float64
	activeAccounts := 0
	inactiveAccounts := 0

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
			&acc.CreatedAt,
			&acc.UpdatedAt,
		); err != nil {
			fmt.Println("accounts scan error:", err)
			return c.Status(500).JSON(latte.M{
				"status":  "error",
				"message": "Não foi possível ler as contas.",
			})
		}

		if acc.IsActive {
			totalBalance += acc.CurrentBalance
			activeAccounts++
		} else {
			inactiveAccounts++
		}

		var accountIncome float64
		var accountExpense float64
		err = a.Db.QueryRowContext(
			c.Context(),
			`SELECT
				COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0)
			 FROM transactions
			 WHERE user_id = ? AND account_id = ?
			   AND transaction_date >= DATE_FORMAT(CURRENT_DATE(), '%Y-%m-01')
			   AND transaction_date < DATE_ADD(DATE_FORMAT(CURRENT_DATE(), '%Y-%m-01'), INTERVAL 1 MONTH)`,
			userID, acc.ID,
		).Scan(&accountIncome, &accountExpense)
		if err != nil {
			return c.Status(500).JSON(latte.M{
				"status":  "error",
				"message": "Não foi possível carregar os movimentos das contas.",
			})
		}
		monthlyIncome += accountIncome
		monthlyExpense += accountExpense

		accounts = append(accounts, AccountView{
			Account:                 acc,
			OpeningBalanceFormatted: utils.FormatKz(acc.OpeningBalance),
			CurrentBalanceFormatted: utils.FormatKz(acc.CurrentBalance),
			MonthlyIncomeFormatted:  utils.FormatKz(accountIncome),
			MonthlyExpenseFormatted: utils.FormatKz(accountExpense),
			AccountTypeLabel:        accountTypeLabel(acc.AccountType),
		})
	}

	if err := rows.Err(); err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar as contas.",
		})
	}

	for i := range accounts {
		if totalBalance > 0 {
			percent := accounts[i].CurrentBalance / totalBalance * 100
			accounts[i].DistributionPercent = fmt.Sprintf("%.1f", percent)
		} else {
			accounts[i].DistributionPercent = "0.0"
		}
	}

	recentRows, err := a.Db.QueryContext(
		c.Context(),
		`SELECT COALESCE(t.description, ''), t.type, t.amount,
		        t.transaction_date, COALESCE(a.name, '')
		 FROM transactions t
		 LEFT JOIN accounts a ON a.id = t.account_id
		 WHERE t.user_id = ?
		 ORDER BY t.transaction_date DESC, t.id DESC
		 LIMIT 5`,
		userID,
	)
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível carregar os movimentos recentes.",
		})
	}
	defer recentRows.Close()

	recent := make([]RecentAccountTransaction, 0)
	for recentRows.Next() {
		var item RecentAccountTransaction
		var description, transactionType, accountName string
		var amount float64
		var transactionDate time.Time
		if err := recentRows.Scan(&description, &transactionType, &amount, &transactionDate, &accountName); err != nil {
			return c.Status(500).JSON(latte.M{
				"status":  "error",
				"message": "Não foi possível ler os movimentos recentes.",
			})
		}
		if strings.TrimSpace(description) == "" {
			if transactionType == "income" {
				description = "Receita"
			} else {
				description = "Despesa"
			}
		}
		item.AccountName = accountName
		item.Description = description
		item.Type = transactionType
		item.Amount = utils.FormatSignedKz(transactionType, amount)
		item.Date = transactionDate.Format("02/01/2006")
		recent = append(recent, item)
	}

	return c.Render("pages/accounts", latte.M{
		"title":              "Contas e Bancos | Konta",
		"isActive":           c.Path(),
		"data":               c.Get("user"),
		"avatar":             c.Get("avatar"),
		"now":                utils.FormatDate(time.Now()),
		"greeting":           utils.Greeting(),
		"categories":         categories,
		"accounts":           accounts,
		"totalBalance":       utils.FormatKz(totalBalance),
		"monthlyIncome":      utils.FormatKz(monthlyIncome),
		"monthlyExpense":     utils.FormatKz(monthlyExpense),
		"activeAccounts":     activeAccounts,
		"inactiveAccounts":   inactiveAccounts,
		"recentTransactions": recent,
		"currency":           c.Get("currency"),
		"inAppNotifications": c.Get("inAppNotifications"),
		"notifications":      c.Get("notifications"),
	})
}

func accountTypeLabel(accountType string) string {
	switch accountType {
	case "cash":
		return "Dinheiro"
	case "wallet":
		return "Carteira digital"
	case "savings":
		return "Poupança"
	default:
		return "Banco"
	}
}

// Store creates a new bank/cash account with an initial balance.
func (a *AccountsController) Store(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Status(401).JSON(latte.M{
			"status":  "error",
			"message": "Sessão expirada.",
		})
	}

	name := strings.TrimSpace(c.Form("name", ""))
	institution := strings.TrimSpace(c.Form("institution", ""))
	accountType := strings.TrimSpace(c.Form("account_type", "bank"))
	openingText := strings.TrimSpace(c.Form("opening_balance", "0"))

	if name == "" || len([]rune(name)) > 100 {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Informe um nome válido para a conta (até 100 caracteres).",
		})
	}

	validTypes := map[string]bool{
		"bank":    true,
		"cash":    true,
		"wallet":  true,
		"savings": true,
	}
	if !validTypes[accountType] {
		accountType = "bank"
	}

	openingBalance, err := parseMoneyInput(openingText)
	if err != nil {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Introduza um saldo inicial válido.",
		})
	}

	res, err := a.Db.ExecContext(
		c.Context(),
		`INSERT INTO accounts (user_id, name, institution, account_type, opening_balance, current_balance, is_active)
		 VALUES (?, ?, NULLIF(?, ''), ?, ?, ?, 1)`,
		userID, name, institution, accountType, openingBalance, openingBalance,
	)
	if err != nil {
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
			return c.Status(409).JSON(latte.M{
				"status":  "error",
				"message": "Já existe uma conta com esse nome.",
			})
		}
		fmt.Println("account insert error:", err)
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível criar a conta.",
		})
	}

	id, _ := res.LastInsertId()

	return c.Status(201).JSON(latte.M{
		"status":  "success",
		"message": "Conta criada com sucesso.",
		"id":      id,
	})
}

// AdjustOpeningBalance updates the initial balance and recalculates current_balance atomically.
func (a *AccountsController) AdjustOpeningBalance(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Status(401).JSON(latte.M{
			"status":  "error",
			"message": "Sessão expirada.",
		})
	}

	accountID, err := strconv.ParseInt(strings.TrimSpace(c.Form("account_id", "")), 10, 64)
	if err != nil || accountID <= 0 {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Conta inválida.",
		})
	}

	newOpening, err := parseMoneyInput(strings.TrimSpace(c.Form("opening_balance", "")))
	if err != nil {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Introduza um saldo inicial válido.",
		})
	}

	tx, err := a.Db.BeginTx(c.Context(), nil)
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível iniciar a transação.",
		})
	}
	defer tx.Rollback()

	var lockedID int64
	err = tx.QueryRowContext(
		c.Context(),
		"SELECT id FROM accounts WHERE id = ? AND user_id = ? FOR UPDATE",
		accountID, userID,
	).Scan(&lockedID)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Status(404).JSON(latte.M{
			"status":  "error",
			"message": "Conta não encontrada.",
		})
	}
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível bloquear a conta.",
		})
	}

	var txDelta float64
	err = tx.QueryRowContext(
		c.Context(),
		`SELECT COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE -amount END), 0)
		 FROM transactions
		 WHERE user_id = ? AND account_id = ?`,
		userID, accountID,
	).Scan(&txDelta)
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível calcular o histórico da conta.",
		})
	}

	var transferDelta float64
	err = tx.QueryRowContext(
		c.Context(),
		`SELECT
			COALESCE(SUM(CASE WHEN to_account_id = ? THEN amount ELSE 0 END), 0) -
			COALESCE(SUM(CASE WHEN from_account_id = ? THEN (amount + fee) ELSE 0 END), 0)
		 FROM account_transfers
		 WHERE user_id = ? AND (from_account_id = ? OR to_account_id = ?)`,
		accountID, accountID, userID, accountID, accountID,
	).Scan(&transferDelta)
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível calcular as transferências da conta.",
		})
	}

	recalculatedBalance := newOpening + txDelta + transferDelta

	_, err = tx.ExecContext(
		c.Context(),
		`UPDATE accounts
		 SET opening_balance = ?, current_balance = ?
		 WHERE id = ? AND user_id = ?`,
		newOpening, recalculatedBalance, accountID, userID,
	)
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível atualizar o saldo inicial.",
		})
	}

	if err := tx.Commit(); err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível confirmar o ajuste.",
		})
	}

	return c.JSON(latte.M{
		"status":          "success",
		"message":         "Saldo inicial atualizado com sucesso.",
		"opening_balance": utils.FormatKz(newOpening),
		"current_balance": utils.FormatKz(recalculatedBalance),
	})
}

// ToggleActive activates or deactivates a user account.
func (a *AccountsController) ToggleActive(c *latte.Ctx) error {
	userID, err := parseSessionUserID(c)
	if err != nil {
		return c.Status(401).JSON(latte.M{
			"status":  "error",
			"message": "Sessão expirada.",
		})
	}

	accountID, err := strconv.ParseInt(strings.TrimSpace(c.Form("account_id", "")), 10, 64)
	if err != nil || accountID <= 0 {
		return c.Status(422).JSON(latte.M{
			"status":  "error",
			"message": "Conta inválida.",
		})
	}

	res, err := a.Db.ExecContext(
		c.Context(),
		`UPDATE accounts
		 SET is_active = IF(is_active = 1, 0, 1)
		 WHERE id = ? AND user_id = ?`,
		accountID, userID,
	)
	if err != nil {
		return c.Status(500).JSON(latte.M{
			"status":  "error",
			"message": "Não foi possível alterar o estado da conta.",
		})
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		return c.Status(404).JSON(latte.M{
			"status":  "error",
			"message": "Conta não encontrada.",
		})
	}

	return c.JSON(latte.M{
		"status":  "success",
		"message": "Estado da conta atualizado.",
	})
}

func parseSessionUserID(c *latte.Ctx) (int64, error) {
	raw := strings.TrimSpace(c.Session().GetString("user_id"))
	if raw == "" {
		return 0, errors.New("missing user_id")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid user_id")
	}
	return id, nil
}

func parseMoneyInput(input string) (float64, error) {
	cleaned := strings.TrimSpace(input)
	cleaned = strings.ReplaceAll(cleaned, "Kz", "")
	cleaned = strings.ReplaceAll(cleaned, "kz", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "\u00a0", "")

	if cleaned == "" {
		return 0, errors.New("empty amount")
	}

	if strings.Contains(cleaned, ",") {
		cleaned = strings.ReplaceAll(cleaned, ".", "")
		cleaned = strings.ReplaceAll(cleaned, ",", ".")
	} else if !isDecimalDotAmount(cleaned) {
		cleaned = strings.ReplaceAll(cleaned, ".", "")
	}

	return strconv.ParseFloat(cleaned, 64)
}
