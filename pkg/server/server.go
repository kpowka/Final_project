package server

import (
	"database/sql"
	"fmt"
	"net/http"
)

func Run(db *sql.DB) error {
	port := "7540"
	webDir := "./web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	fmt.Printf("Сервер запущен на http://localhost:%s\n", port)
	return http.ListenAndServe(":"+port, nil)
}
