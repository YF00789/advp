package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-Time] ID: %d | Name: %s | Monthly Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Part-Time] ID: %d | Name: %s | Hourly Rate: %.2f | Hours: %.1f", p.ID, p.Name, p.HourlyRate, p.HoursWorked)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, e := range c.Employees {
		fmt.Println(e.GetDetails())
	}
}

func Run() {
	c := NewCompany()
	fmt.Println("\nCompany")
	e1 := FullTimeEmployee{ID: 1, Name: "Amina", MonthlySalary: 450000}
	e2 := PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 3500, HoursWorked: 20}
	if err := c.AddEmployee(e1.ID, e1); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(e2.ID, e2); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(e1.ID, e1); err != nil {
		fmt.Println("Duplicate test error:", err)
	}
	c.ListEmployees()
}
