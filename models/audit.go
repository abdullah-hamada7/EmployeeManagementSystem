package models

import "time"

type EmployeeAudit struct {
	ID         int       `json:"id"`
	EmployeeID int       `json:"employee_id"`
	Action     string    `json:"action"`
	ActionDate time.Time `json:"action_date"`
}
