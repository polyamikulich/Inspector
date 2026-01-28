package testdata

// Person - человек
type Person struct {
	FirstName string `json:"first_name" db:"first_name"`
	LastName  string `json:"last_name" db:"last_name"`
	Age       int    `json:"age" validate:"min=0,max=150"`
}

// GetFullName - метод Person
func (p Person) GetFullName() string {
	return p.FirstName + " " + p.LastName
}

// SetAge - pointer receiver метод
func (p *Person) SetAge(age int) {
	p.Age = age
}

// Employee - сотрудник (встраивает Person)
type Employee struct {
	Person                // Встраивание
	EmployeeID   int      `json:"employee_id"`
	Department   string   `json:"department"`
	Skills       []string `json:"skills"`
	privateField string   // Неэкспортируемое поле
}

// GetID - метод Employee
func (e Employee) GetID() int {
	return e.EmployeeID
}

// AddSkill - pointer receiver
func (e *Employee) AddSkill(skill string) {
	e.Skills = append(e.Skills, skill)
}

// Manager - менеджер (встраивает Employee)
type Manager struct {
	Employee              // Встраивание
	TeamSize     int      `json:"team_size"`
	Budget       float64  `json:"budget"`
	Subordinates []string `json:"subordinates"`
}

// IncreaseBudget - метод Manager
func (m *Manager) IncreaseBudget(amount float64) {
	m.Budget += amount
}

// GetTeamInfo - метод с возвратом нескольких значений
func (m Manager) GetTeamInfo() (int, []string) {
	return m.TeamSize, m.Subordinates
}
