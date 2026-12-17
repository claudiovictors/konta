package main

import (
	"log"

	latte "github.com/claudiovictors/lattego"
	"github.com/claudiovictorsd/konta/src/controllers"
)

func main() {
	app := latte.New(latte.Config{
		View:            "views/**/*.html",
		Static:          "public/",
		StaticPrefix:    "/",
		ReloadTemplates: true,
	})

	app.Use(latte.Logger(), latte.Recover())

	auth := controllers.NewAuthController()
	home := controllers.NewHomeController()
	budget := controllers.NewBudgetController()
	report := controllers.NewReportsController()
	setting := controllers.NewSettingsController()
	transi := controllers.NewTransitionController()

	app.GET("/", auth.Index)
	app.GET("/register", auth.Register)
	app.GET("/dashboard", home.Index)
	app.GET("/transactions", transi.Index)
	app.GET("/budgets", budget.Index)
	app.GET("/reports", report.Index)
	app.GET("/settings", setting.Index)

	log.Fatal(app.Run(":4000"))
}
