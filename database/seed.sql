INSERT INTO Departments (Name, Location) VALUES 
('IT', 'Egypt'),
('HR', 'Egypt'),
GO

INSERT INTO Employees (FirstName, LastName, Email, Salary, DepartmentID) VALUES
('Abdullah', 'Hamada', 'abdullah@test.com', 85000.00, (SELECT ID FROM Departments WHERE Name = 'IT')),
('Abdu2llah', 'Ham2ada', 'abdullah2@test.com', 65000.00, (SELECT ID FROM Departments WHERE Name = 'HR')),
GO
