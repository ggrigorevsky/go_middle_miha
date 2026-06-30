package lesson9

import (
	"errors"
	"fmt"
	"os"
)

// CustomError - кастомная ошибка
type CustomError struct {
	Message string
	Code    int
}

func (e *CustomError) Error() string {
	return fmt.Sprintf("ошибка %d: %s", e.Code, e.Message)
}

// Конкретные экземпляры ошибок для errors.Is
var (
	ErrNotFound    = errors.New("не найдено")
	ErrInvalidData = errors.New("неверные данные")
)

func processFile(path string) error {
	// Симулируем разные типы ошибок
	if path == "" {
		return ErrInvalidData // конкретное значение
	}

	if path == "/missing.txt" {
		return ErrNotFound // конкретное значение
	}

	if path == "/system.txt" {
		return &CustomError{
			Message: "доступ запрещен",
			Code:    403,
		}
	}

	// Ошибка от стандартной библиотеки
	if path == "/etc/passwd" {
		return os.ErrPermission
	}

	return nil
}

func ErrExample() {
	testPaths := []string{"", "/missing.txt", "/system.txt", "/etc/passwd", "/valid.txt"}

	for _, path := range testPaths {
		err := processFile(path)
		fmt.Printf("Путь: %s\n", path)

		if err == nil {
			fmt.Println("  Успех!")
			continue
		}

		// Использование errors.Is
		fmt.Println("  Проверка errors.Is:")
		if errors.Is(err, ErrNotFound) {
			fmt.Println("    - Это ошибка 'не найдено'")
		}
		if errors.Is(err, ErrInvalidData) {
			fmt.Println("    - Это ошибка 'неверные данные'")
		}
		if errors.Is(err, os.ErrPermission) {
			fmt.Println("    - Это ошибка прав доступа OS")
		}

		// Использование errors.As
		fmt.Println("  Проверка errors.As:")
		var customErr *CustomError
		if errors.As(err, &customErr) {
			fmt.Printf("    - Это CustomError: код=%d, сообщение=%s\n",
				customErr.Code, customErr.Message)
		}

		fmt.Println()
	}
}
