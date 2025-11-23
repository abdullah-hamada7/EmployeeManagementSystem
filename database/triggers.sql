CREATE TRIGGER trg_EmployeeAudit
ON Employees
AFTER INSERT, UPDATE, DELETE
AS
BEGIN
    SET NOCOUNT ON;

    DECLARE @Action NVARCHAR(50);
    
    IF EXISTS (SELECT * FROM inserted) AND EXISTS (SELECT * FROM deleted)
        SET @Action = 'UPDATE';
    ELSE IF EXISTS (SELECT * FROM inserted)
        SET @Action = 'INSERT';
    ELSE
        SET @Action = 'DELETE';

    INSERT INTO EmployeeAudit (EmployeeID, Action, ActionDate)
    SELECT 
        COALESCE(i.ID, d.ID),
        @Action,
        GETDATE()
    FROM inserted i
    FULL OUTER JOIN deleted d ON i.ID = d.ID;
END;
GO
