package main

import (
	"log"
	"mssql-go-app/db"
	"mssql-go-app/handlers"
	"net/http"
)

func main() {

	server := "localhost"
	port := 1433
	user := "sa"
	password := "Admin@12345"
	database := "Company"


	err := db.Connect(server, user, password, database, port)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}


	http.Handle("/", http.FileServer(http.Dir("./static")))
	http.HandleFunc("/api/employees", handlers.GetEmployeesHandler)
	http.HandleFunc("/api/employees/details", handlers.GetEmployeeDetailsHandler)
	http.HandleFunc("/api/employees/create", handlers.CreateEmployeeHandler)
	http.HandleFunc("/api/employees/update", handlers.UpdateEmployeeHandler)
	http.HandleFunc("/api/employees/delete", handlers.DeleteEmployeeHandler)
	http.HandleFunc("/api/bonus", handlers.CalculateBonusHandler)
	http.HandleFunc("/api/audit", handlers.GetEmployeeAuditsHandler)

	log.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
