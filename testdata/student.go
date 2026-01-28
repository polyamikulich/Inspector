package testdata

type Human struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// GetName - другое имя метода
func (h Human) GetName() string {
	return h.Name // Теперь это работает
}

type Student struct {
	Human
	StudentID int    `json:"student_id"`
	Grade     string `json:"grade"`
}

// GetID - метод Student
func (s Student) GetID() int {
	return s.StudentID
}

// SetGrade - метод с указателем
func (s *Student) SetGrade(grade string) {
	s.Grade = grade
}
