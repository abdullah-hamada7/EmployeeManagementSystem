CREATE VIEW vw_EmployeeDetails AS
SELECT 
    e.ID,
    e.FirstName,
    e.LastName,
    e.Email,
    e.Salary,
    d.Name AS DepartmentName,
    d.Location
FROM Employees e
LEFT JOIN Departments d ON e.DepartmentID = d.ID;
GO
