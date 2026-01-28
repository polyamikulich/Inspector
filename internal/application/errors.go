package application

// UsageError — ошибка некорректного использования утилиты (exit code 2).
type UsageError struct {
	Msg string
}

func (e *UsageError) Error() string { return e.Msg }

func NewUsageError(msg string) *UsageError { return &UsageError{Msg: msg} }
