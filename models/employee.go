package models

import "time"

type Employee struct {
	ID           int
	FirstName    string
	LastName     string
	Email        string
	Salary       float64
	DepartmentID int
	CreatedAt    time.Time
}

type EmployeeDetail struct {
	ID             int
	FirstName      string
	LastName       string
	Email          string
	Salary         float64
	DepartmentName string
	Location       string
}


