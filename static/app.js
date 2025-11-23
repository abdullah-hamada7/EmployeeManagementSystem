document.addEventListener('DOMContentLoaded', () => {
    const empForm = document.getElementById('empForm');
    const empTableBody = document.querySelector('#empTable tbody');
    const auditTableBody = document.querySelector('#auditTable tbody');
    const clearBtn = document.getElementById('clearBtn');

    fetchEmployees();
    fetchAuditLogs();

    empForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const id = document.getElementById('empId').value;
        const employee = {
            FirstName: document.getElementById('firstName').value,
            LastName: document.getElementById('lastName').value,
            Email: document.getElementById('email').value,
            Salary: parseFloat(document.getElementById('salary').value),
            DepartmentID: parseInt(document.getElementById('departmentId').value)
        };

        if (id) {
            employee.ID = parseInt(id);
            await updateEmployee(employee);
        } else {
            await createEmployee(employee);
        }

        clearForm();
        fetchEmployees();
        fetchAuditLogs();
    });

    clearBtn.addEventListener('click', clearForm);

    async function fetchEmployees() {
        try {
            const response = await fetch('/api/employees/details');
            const employees = await response.json();
            renderTable(employees);
        } catch (error) {
            console.error('Error fetching employees:', error);
        }
    }

    function renderTable(employees) {
        empTableBody.innerHTML = '';
        if (!employees) return;

        employees.forEach(emp => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${emp.ID}</td>
                <td>${emp.FirstName} ${emp.LastName}</td>
                <td>${emp.Email}</td>
                <td>$${emp.Salary.toFixed(2)}</td>
                <td>${emp.DepartmentName || 'N/A'}</td>
                <td>${emp.Location || 'N/A'}</td>
                <td>
                    <button class="action-btn edit-btn" onclick="editEmployee(${emp.ID}, '${emp.FirstName}', '${emp.LastName}', '${emp.Email}', ${emp.Salary}, '${emp.DepartmentName}')">Edit</button>
                    <button class="action-btn delete-btn" onclick="deleteEmployee(${emp.ID})">Delete</button>
                    <button class="action-btn bonus-btn" onclick="calculateBonus(${emp.Salary})">Bonus</button>
                </td>
            `;
            empTableBody.appendChild(tr);
        });
    }

    async function createEmployee(emp) {
        try {
            const response = await fetch('/api/employees/create', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(emp)
            });
            if (!response.ok) throw new Error('Failed to create');
        } catch (error) {
            alert('Error creating employee: ' + error.message);
        }
    }

    async function updateEmployee(emp) {
        try {
            const response = await fetch('/api/employees/update', {
                method: 'PUT',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(emp)
            });
            if (!response.ok) throw new Error('Failed to update');
        } catch (error) {
            alert('Error updating employee: ' + error.message);
        }
    }

    window.deleteEmployee = async (id) => {
        if (!confirm('Are you sure?')) return;
        try {
            const response = await fetch(`/api/employees/delete?id=${id}`, { method: 'DELETE' });
            if (!response.ok) throw new Error('Failed to delete');
            if (!response.ok) throw new Error('Failed to delete');
            fetchEmployees();
            fetchAuditLogs();
        } catch (error) {
            alert('Error deleting employee: ' + error.message);
        }
    };

    window.editEmployee = (id, firstName, lastName, email, salary, deptName) => {
        document.getElementById('empId').value = id;
        document.getElementById('firstName').value = firstName;
        document.getElementById('lastName').value = lastName;
        document.getElementById('email').value = email;
        document.getElementById('salary').value = salary;
        document.getElementById('departmentId').value = 1;
    };

    window.calculateBonus = async (salary) => {
        try {
            const response = await fetch(`/api/bonus?salary=${salary}`);
            const data = await response.json();
            alert(`Yearly Bonus: $${data.bonus.toFixed(2)}`);
        } catch (error) {
            alert('Error calculating bonus');
        }
    };

    function clearForm() {
        document.getElementById('empId').value = '';
        empForm.reset();
    }

    async function fetchAuditLogs() {
        try {
            const response = await fetch('/api/audit');
            const logs = await response.json();
            renderAuditTable(logs);
        } catch (error) {
            console.error('Error fetching audit logs:', error);
        }
    }

    function renderAuditTable(logs) {
        auditTableBody.innerHTML = '';
        if (!logs) return;

        logs.forEach(log => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${log.id}</td>
                <td>${log.employee_id}</td>
                <td>${log.action}</td>
                <td>${new Date(log.action_date).toLocaleString()}</td>
            `;
            auditTableBody.appendChild(tr);
        });
    }
});
