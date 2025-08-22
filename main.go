package main

import (
	"log"

	"FINAL/pkg/api"
	"FINAL/pkg/db"
	"FINAL/pkg/server"
)

func main() {

	database, err := db.Init()
	if err != nil {
		log.Fatalf("не удалось инициализировать БД: %v", err)
	}
	defer database.Close()

	api.Database = database

	api.Init()

	if err := server.Run(database.Conn); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
