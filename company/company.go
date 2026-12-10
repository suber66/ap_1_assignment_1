package company

import (
	"errors"
	"fmt"
	"strconv"
)

// C1
type Employee interface {
	GetDetails() string
}

// C2
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked int
}

func (e FullTimeEmployee) GetDetails() string {
	return strconv.FormatUint(e.ID, 10) + ": " + e.Name + " salary: " + strconv.FormatFloat(e.MonthlySalary, 'f', -1, 64) + "$"
}

func (e PartTimeEmployee) GetDetails() string {
	return strconv.FormatUint(e.ID, 10) + ": " + e.Name + " hourly rate: " + strconv.FormatFloat(e.HourlyRate, 'f', -1, 64) + "$" + " hours worked: " + strconv.Itoa(e.HoursWorked)
}

// C3
type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	var company *Company = &Company{
		Employees: make(map[uint64]Employee),
	}
	return company
}

// C4
func (company *Company) AddEmployee(id uint64, e Employee) error {
	_, ok := company.Employees[id]
	if ok {
		return errors.New("ID already exists")
	}
	company.Employees[id] = e
	return nil
}

// C5
func (company Company) ListEmployees() {
	for _, e := range company.Employees {
		fmt.Println(e.GetDetails())
	}
}
