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

// Console for main
func (company *Company) Console() {
	run := true
	for run {
		var input int
		fmt.Println("1.Add FullTime Employee 2.Add PartTime Employee 3.List Employees 0.Back")
		fmt.Print("> ")
		fmt.Scanln(&input)
		switch input {
		case 1:
			var id uint64
			var name string
			var salary float64
			fmt.Print("ID: ")
			fmt.Scanln(&id)
			fmt.Print("Name: ")
			fmt.Scanln(&name)
			fmt.Print("Salary: ")
			fmt.Scanln(&salary)
			err := company.AddEmployee(id, FullTimeEmployee{
				ID:            id,
				Name:          name,
				MonthlySalary: salary,
			})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added")
			}
		case 2:
			var id uint64
			var name string
			var hourlyRate float64
			var hoursWorked int
			fmt.Print("ID: ")
			fmt.Scanln(&id)
			fmt.Print("Name: ")
			fmt.Scanln(&name)
			fmt.Print("Hourly Rate: ")
			fmt.Scanln(&hourlyRate)
			fmt.Print("Hours Worked: ")
			fmt.Scanln(&hoursWorked)
			err := company.AddEmployee(id, PartTimeEmployee{
				ID:          id,
				Name:        name,
				HourlyRate:  hourlyRate,
				HoursWorked: hoursWorked,
			})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added")
			}
		case 3:
			company.ListEmployees()
		case 0:
			run = false
		default:
			fmt.Println("Wrong input")
		}
	}
}
