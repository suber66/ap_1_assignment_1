package company

import "strconv"

//C1
type Employee interface {
	GetDetails() string
}

//C2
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
