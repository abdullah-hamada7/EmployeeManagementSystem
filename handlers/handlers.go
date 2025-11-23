package handlers

import (
	"encoding/json"
	"mssql-go-app/models"
	"mssql-go-app/repository"
	"net/http"
	"strconv"
)


func GetEmployeesHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	employees, err := repository.GetAllEmployees(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employees)
}


func GetEmployeeDetailsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	details, err := repository.GetEmployeeDetails(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(details)
}


func CreateEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	id, err := repository.AddEmployee(ctx, &emp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int{"id": id})
}


func UpdateEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	if err := repository.UpdateEmployee(ctx, &emp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}


func DeleteEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	if err := repository.DeleteEmployee(ctx, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}


func CalculateBonusHandler(w http.ResponseWriter, r *http.Request) {
	salaryStr := r.URL.Query().Get("salary")
	salary, err := strconv.ParseFloat(salaryStr, 64)
	if err != nil {
		http.Error(w, "Invalid Salary", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	bonus, err := repository.CalculateBonus(ctx, salary)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]float64{"bonus": bonus})
}

func GetEmployeeAuditsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	audits, err := repository.GetEmployeeAudits(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(audits)
}
