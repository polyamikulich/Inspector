package testdata

import "time"

// Speaker - интерфейс
type Speaker interface {
	Speak() string
}

// Runner - интерфейс
type Runner interface {
	Run() string
}

// Worker - интерфейс с несколькими методами
type Worker interface {
	Work() string
	GetSalary() float64
}

type Animal struct {
	Name      string    `json:"name" xml:"name"`
	BirthDate time.Time `json:"birth_date" xml:"birth_date"`
}

// Dog - реализует Speaker и Runner
type Dog struct {
	Animal
	Breed string `json:"breed"`
}

// Speak - реализация интерфейса Speaker
func (d Dog) Speak() string {
	return "Woof!"
}

// Run - реализация интерфейса Runner
func (d Dog) Run() string {
	return "Dog is running fast!"
}

// Bark - собственный метод Dog
func (d Dog) Bark() string {
	return "Loud bark!"
}

// Developer - реализует Worker
type Developer struct {
	Employee
	Languages []string `json:"languages"`
	Salary    float64  `json:"salary"`
}

// Work - реализация Worker
func (d Developer) Work() string {
	return "Writing code in " + d.getMainLanguage()
}

// GetSalary - реализация Worker
func (d Developer) GetSalary() float64 {
	return d.Salary
}

// private метод
func (d Developer) getMainLanguage() string {
	if len(d.Languages) > 0 {
		return d.Languages[0]
	}
	return "unknown"
}

// CodeReview - собственный метод Developer
func (d *Developer) CodeReview(code string) string {
	return "Reviewing code: " + code
}
