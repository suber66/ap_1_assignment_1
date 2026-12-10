package company

import "strconv"

//C1
type Employee interface {
	GetDetails() string
}

//C2
type FullTimeEmployee struct {
	ID, Name      string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID, Name    string
	HourlyRate  float64
	HoursWorked int
}

func (e FullTimeEmployee) GetDetails() string {
	return e.ID + ": " + e.Name + " salary: " + strconv.FormatFloat(e.MonthlySalary, 'f', -1, 64) + "$"
}

func (e PartTimeEmployee) GetDetails() string {
	return e.ID + ": " + e.Name + " hourly rate: " + strconv.FormatFloat(e.HourlyRate, 'f', -1, 64) + "$" + " hours worked: " + strconv.Itoa(e.HoursWorked)
}
