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
	home := controllers.NewHomeController()
	budget := controllers.NewBudgetController()
	report := controllers.NewReportsController()
	setting := controllers.NewSettingsController()
	transi := controllers.NewTransitionController()
	profile := controllers.NewProfileController(db)

	// Rotas públicas / visitantes (redirecionam se já estiver autenticado)
	app.With(middlewares.GuestMiddleware()).GET("/", auth.Index)
	app.With(latte.RateLimit(10, time.Minute)).POST("/login", auth.Login)

	app.With(middlewares.GuestMiddleware()).GET("/register", auth.Register)
	app.With(latte.RateLimit(10, time.Minute)).POST("/register", auth.Store)

	// Rotas protegidas (exigem sessão autenticada válida)
	app.With(middlewares.AuthMiddleware(db)).GET("/dashboard", home.Index)
	app.With(middlewares.AuthMiddleware(db)).GET("/logout", auth.Logout)
	app.With(middlewares.AuthMiddleware(db)).GET("/transactions", transi.Index)
	app.With(middlewares.AuthMiddleware(db)).GET("/budgets", budget.Index)
	app.With(middlewares.AuthMiddleware(db)).GET("/reports", report.Index)
	app.With(middlewares.AuthMiddleware(db)).GET("/settings", setting.Index)

	// Update & Delete Profile
	app.With(middlewares.AuthMiddleware(db)).POST("/users/update", profile.Update)

	// 6. Inicialização do Servidor HTTP
	log.Fatal(app.Run(cfg.App.Port))
}
