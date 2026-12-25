package main

import (
	"log"
	"time"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/config"
	"github.com/claudiovictorsd/konta/src/controllers"
	"github.com/claudiovictorsd/konta/src/middlewares"
	"github.com/claudiovictorsd/konta/src/utils"
)

func main() {

	// 1. Inicialização do Framework e Configurações
	app := latte.New(latte.Config{
		View:            "views/**/*.html",
		Static:          "public/",
		StaticPrefix:    "/",
		ReloadTemplates: true,
		EnvFiles:        []string{"config.toml"},
	})

	// Carrega e valida as configurações do ficheiro config.toml na struct Config
	var cfg config.Config
	if err := app.BindConfig(&cfg); err != nil {
		log.Fatal(err)
	}

	db, err := cfg.Database.Connect()

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Configura o armazenamento de sessão via cookies assinados
	app.Use(latte.UseSession(latte.SessionConfig{
		Secret:     cfg.Session.Secret,
		CookieName: cfg.Session.CookieName,
		MaxAge:     time.Duration(cfg.Session.MaxAgeHours) * time.Hour,
		Secure:     cfg.Session.Secure,
		SameSite:   utils.SessionSameSite(cfg.Session.SameSite),
	}))

	// Regista logs de requisições e recupera de panics para evitar queda do servidor
	app.Use(latte.Logger(), latte.Recover())

	// 4. Instanciação dos Controladores
	auth := controllers.NewAuthController(db)
	home := controllers.NewHomeController(db)
	budget := controllers.NewBudgetController(db)
	report := controllers.NewReportsController(db)
	setting := controllers.NewSettingsController(db)
	transi := controllers.NewTransitionController(db)
	profile := controllers.NewProfileController(db)
	accounts := controllers.NewAccountsController(db)

	// Rotas públicas / visitantes (redirecionam se já estiver autenticado)
	app.With(middlewares.GuestMiddleware()).GET("/", auth.Index)
	app.With(middlewares.GuestMiddleware()).GET("/login", auth.Index)
	app.With(latte.RateLimit(10, time.Minute)).POST("/login", auth.Login)

	app.With(middlewares.GuestMiddleware()).GET("/register", auth.Register)
	app.With(latte.RateLimit(10, time.Minute)).POST("/register", auth.Store)

	// Account
	app.With(middlewares.AuthMiddleware(db)).GET("/accounts", accounts.Index)
	app.With(middlewares.AuthMiddleware(db), latte.RateLimit(15, time.Minute)).POST("/accounts", accounts.Store)
	app.With(middlewares.AuthMiddleware(db), latte.RateLimit(15, time.Minute)).POST("/accounts/opening-balance", accounts.AdjustOpeningBalance)
	app.With(middlewares.AuthMiddleware(db), latte.RateLimit(15, time.Minute)).POST("/accounts/toggle", accounts.ToggleActive)

	// Rotas protegidas (exigem sessão autenticada válida)
	app.With(middlewares.AuthMiddleware(db)).GET("/dashboard", home.Index)
	app.With(middlewares.AuthMiddleware(db)).GET("/logout", auth.Logout)

	// transition
	app.With(middlewares.AuthMiddleware(db)).GET("/transactions", transi.Index)
	app.With(middlewares.AuthMiddleware(db), latte.RateLimit(10, time.Minute)).POST("/transactions", transi.Store)

	app.With(middlewares.AuthMiddleware(db)).GET("/budgets", budget.Index)
	app.With(middlewares.AuthMiddleware(db), latte.RateLimit(15, time.Minute)).POST("/budgets", budget.Store)
	app.With(middlewares.AuthMiddleware(db)).GET("/reports", report.Index)
	app.With(middlewares.AuthMiddleware(db)).GET("/settings", setting.Index)
	app.With(middlewares.AuthMiddleware(db)).POST("/settings/preferences", setting.UpdatePreferences)
	app.With(middlewares.AuthMiddleware(db)).POST("/settings/password", setting.UpdatePassword)

	// Update & Delete Profile
	app.With(middlewares.AuthMiddleware(db)).POST("/users/update", profile.Update)

	// 6. Inicialização do Servidor HTTP
	log.Fatal(app.Run(cfg.App.Port))
}
