CREATE PROCEDURE sp_AddEmployee
    @FirstName NVARCHAR(50),
    @LastName NVARCHAR(50),
    @Email NVARCHAR(100),
    @Salary DECIMAL(18, 2),
    @DepartmentID INT
AS
BEGIN
    INSERT INTO Employees (FirstName, LastName, Email, Salary, DepartmentID)
    VALUES (@FirstName, @LastName, @Email, @Salary, @DepartmentID);
    
    SELECT SCOPE_IDENTITY() AS EmployeeID;
END;
GO

CREATE PROCEDURE sp_GetEmployee
    @ID INT
AS
BEGIN
    SELECT * FROM Employees WHERE ID = @ID;
END;
GO

CREATE PROCEDURE sp_UpdateEmployee
    @ID INT,
    @FirstName NVARCHAR(50),
    @LastName NVARCHAR(50),
    @Email NVARCHAR(100),
    @Salary DECIMAL(18, 2),
    @DepartmentID INT
AS
BEGIN
    UPDATE Employees
    SET FirstName = @FirstName,
        LastName = @LastName,
        Email = @Email,
        Salary = @Salary,
        DepartmentID = @DepartmentID
    WHERE ID = @ID;
END;
GO

CREATE PROCEDURE sp_DeleteEmployee
    @ID INT
AS
BEGIN
    DELETE FROM Employees WHERE ID = @ID;
END;
GO

CREATE PROCEDURE sp_GetAllEmployees
AS
BEGIN
    SELECT * FROM Employees;
END;
GO
