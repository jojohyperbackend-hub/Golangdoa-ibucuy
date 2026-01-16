package main

import (
	"log"
	"net/http"
	"os"

	"doa-ibucuy/api"
	"doa-ibucuy/config"
	"doa-ibucuy/model"
	"doa-ibucuy/presenter"
)

func main() {
	// Init database
	db, err := config.InitDB()
	if err != nil {
		log.Fatal("DB error:", err)
	}
	defer db.Close()

	// MVP wiring
	userModel := model.NewUserModel(db)
	userPresenter := presenter.NewUserPresenter(userModel)

	// Register routes
	api.RegisterRoutes(userPresenter)

	// App port
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("🚀 doa-ibucuy running on port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
