package repository

import (
	"context"
	"database/sql"

	"mssql-go-app/db"
	"mssql-go-app/models"
)


func AddEmployee(ctx context.Context, emp *models.Employee) (int, error) {
	var newID int
	err := db.DB.QueryRowContext(ctx, "EXEC sp_AddEmployee @FirstName, @LastName, @Email, @Salary, @DepartmentID",
		sql.Named("FirstName", emp.FirstName),
		sql.Named("LastName", emp.LastName),
		sql.Named("Email", emp.Email),
		sql.Named("Salary", emp.Salary),
		sql.Named("DepartmentID", emp.DepartmentID),
	).Scan(&newID)

	if err != nil {
		return 0, err
	}
	return newID, nil
}


func GetEmployee(ctx context.Context, id int) (*models.Employee, error) {
	row := db.DB.QueryRowContext(ctx, "EXEC sp_GetEmployee @ID", sql.Named("ID", id))
	var emp models.Employee
	err := row.Scan(&emp.ID, &emp.FirstName, &emp.LastName, &emp.Email, &emp.Salary, &emp.DepartmentID, &emp.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &emp, nil
}


func GetEmployeeAudits(ctx context.Context) ([]models.EmployeeAudit, error) {
	query := `SELECT ID, EmployeeID, Action, ActionDate FROM EmployeeAudit ORDER BY ActionDate DESC`
	rows, err := db.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var audits []models.EmployeeAudit
	for rows.Next() {
		var a models.EmployeeAudit
		if err := rows.Scan(&a.ID, &a.EmployeeID, &a.Action, &a.ActionDate); err != nil {
			return nil, err
		}
		audits = append(audits, a)
	}
	return audits, nil
}


func UpdateEmployee(ctx context.Context, emp *models.Employee) error {
	_, err := db.DB.ExecContext(ctx, "EXEC sp_UpdateEmployee @ID, @FirstName, @LastName, @Email, @Salary, @DepartmentID",
		sql.Named("ID", emp.ID),
		sql.Named("FirstName", emp.FirstName),
		sql.Named("LastName", emp.LastName),
		sql.Named("Email", emp.Email),
		sql.Named("Salary", emp.Salary),
		sql.Named("DepartmentID", emp.DepartmentID),
	)
	return err
}


func DeleteEmployee(ctx context.Context, id int) error {
	_, err := db.DB.ExecContext(ctx, "EXEC sp_DeleteEmployee @ID", sql.Named("ID", id))
	return err
}


func GetAllEmployees(ctx context.Context) ([]models.Employee, error) {
	rows, err := db.DB.QueryContext(ctx, "EXEC sp_GetAllEmployees")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		if err := rows.Scan(&emp.ID, &emp.FirstName, &emp.LastName, &emp.Email, &emp.Salary, &emp.DepartmentID, &emp.CreatedAt); err != nil {
			return nil, err
		}
		employees = append(employees, emp)
	}
	return employees, nil
}


func GetEmployeeDetails(ctx context.Context) ([]models.EmployeeDetail, error) {
	rows, err := db.DB.QueryContext(ctx, "SELECT * FROM vw_EmployeeDetails")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var details []models.EmployeeDetail
	for rows.Next() {
		var d models.EmployeeDetail

		if err := rows.Scan(&d.ID, &d.FirstName, &d.LastName, &d.Email, &d.Salary, &d.DepartmentName, &d.Location); err != nil {
			return nil, err
		}
		details = append(details, d)
	}
	return details, nil
}


func CalculateBonus(ctx context.Context, salary float64) (float64, error) {
	var bonus float64

	err := db.DB.QueryRowContext(ctx, "SELECT dbo.fn_CalculateYearlyBonus(@Salary)", sql.Named("Salary", salary)).Scan(&bonus)
	if err != nil {
		return 0, err
	}
	return bonus, nil
}
