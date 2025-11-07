package main

import (
	"bufio" // Package for buffered input/output, used to read text from the user
	// Пакет для буферизированного ввода/вывода, используется для чтения текста от пользователя
	"fmt" // Package for formatted I/O operations (print and scan)
	// Пакет для форматированных операций ввода/вывода (печать и считывание)
	"math" // Package providing basic math functions including power function
	// Пакет, предоставляющий базовые математические функции, включая функцию возведения в степень
	"os" // Package providing operating system functionality (reading from stdin)
	// Пакет, предоставляющий функционал операционной системы (чтение с stdin)
	"strconv" // Package to convert strings to other types (e.g. float64)
	// Пакет для преобразования строк в другие типы (например, float64)
	"strings" // Package providing string manipulation functions
	// Пакет для работы со строками
)

func main() {

	reader := bufio.NewReader(os.Stdin) // Create a new reader reading from standard input (keyboard)
	// Создаем ридер для чтения ввода пользователя с клавиатуры

	fmt.Println("Input mathematical expression. For example: 3 + 5")
	// Print prompt to enter a mathematical expression
	// Печатаем приглашение для пользователя ввести математическое выражение

	input, _ := reader.ReadString('\n')
	// Read the line entered by the user until newline character ('\n')
	// Читаем строку, введённую пользователем, до символа новой строки ('\n')

	input = strings.TrimSpace(input)
	// Remove spaces at the beginning and end of the entered string
	// Удаляем пробелы в начале и конце введённой строки

	parts := strings.Split(input, " ")
	// Split the string into parts by space, expecting: [number, operator, number]
	// Разбиваем строку на части по пробелу, ожидаем получить: [число, оператор, число]

	if len(parts) != 3 {
		fmt.Println("Error: enter mathematical expression: number, operation, number")
		return
	}
	// Check that there are exactly 3 parts — if not, print error and stop program
	// Проверяем, что частей ровно 3 — если нет, выводим ошибку и прерываем программу

	for i, part := range parts {
		fmt.Printf("Part %d: %s\n", i, part)
	}
	// Print each part with its index for clarity
	// Выводим каждую часть со своим индексом для наглядности

	num_1, err := strconv.ParseFloat(parts[0], 64)
	// Convert first part (number) from string to float64
	// Преобразуем первую часть (число) из строки в число с плавающей точкой (float64)

	if err != nil {
		fmt.Println("Error: input only number")
		return
	}
	// If conversion failed — print error and stop program
	// Если преобразование не удалось — выводим ошибку и прерываем программу

	op := parts[1]
	// Assign operator (second part)
	// Записываем оператор (вторая часть)

	if op != "+" && op != "-" && op != "*" && op != "/" && op != "^" {
		fmt.Println("Error: use only '+', '-', '/', '*', '^'")
		return
	}
	// Check if operator is one of the allowed ones; otherwise, error and exit
	// Проверяем, что оператор один из разрешённых, иначе — ошибка и выход

	num_2, err := strconv.ParseFloat(parts[2], 64)
	// Convert third part (number) from string to float64
	// Преобразуем третью часть (число) из строки в float64

	if err != nil {
		fmt.Println("Error: input only number")
		return
	}
	// Check for conversion error
	// Проверяем на ошибку преобразования

	result, err := calculate(num_1, num_2, op)
	// Call calculate function which performs the required operation
	// Вызываем функцию calculate для выполнения нужной операции

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	// If calculate returned an error (e.g., divide by zero), print it and stop
	// Если calculate вернула ошибку (например, деление на 0), выводим её и прерываем выполнение

	fmt.Printf("Result: %.2f\n", result)
	// Print the result with two decimal places
	// Выводим результат с двумя знаками после запятой
}

func calculate(a float64, b float64, op string) (float64, error) {

	if op == "/" && b == 0 { // Обработка ошибки деления на ноль	// Handle division by zero error
		return 0, fmt.Errorf("uncorrect operation: you can't use '/' with 0")
	} else if op == "+" { // Операция сложения // Addition operation
		return a + b, nil
	} else if op == "-" { // Операция вычитания // Subtraction operation
		return a - b, nil
	} else if op == "*" { // Операция умножения // Multiplication operation
		return a * b, nil
	} else if op == "/" { // Операция деления   // Division operation
		return a / b, nil
	} else if op == "^" { // Возведение в степень // Exponentiation operation (power)
		return math.Pow(a, b), nil
	} else {
		return 0, fmt.Errorf("uncorrect operation: use only '+', '-', '*', '/', '^'")
	}
	// Unknown operator error
	// Ошибка при неизвестном операторе
}
