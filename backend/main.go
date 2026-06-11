package main

import (
"log"
"markmedown/config"
"markmedown/database"
"markmedown/routes"
)

// @title           MarkMeDown API
// @version         1.0
// @description     Notes management system with markdown support.

// @host            localhost:8080
// @BasePath        /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
cfg := config.Load()
db, err := database.Init(cfg)
if err != nil {
log.Fatalf("failed to connect database: %v", err)
}

r := routes.SetupRouter(db)
log.Printf("Starting server on port %s", cfg.ServerPort)
if err := r.Run(":" + cfg.ServerPort); err != nil {
log.Fatal(err)
}
}