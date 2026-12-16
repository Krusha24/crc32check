package main

import (
	"bufio"
	"crc32check/crc"
	"errors"
	"fmt"
	"os"
	"strings"
)

func parsePath(s string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(s), "\""))
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Введите путь к файлу: ")
	scanner.Scan()
	path := parsePath(scanner.Text())

	fmt.Println("Введите ожидаемую сумму файла: ")
	scanner.Scan()
	expectedSum := scanner.Text()

	f, err := os.Open(path)
	if err != nil {
		fmt.Printf("Непредвиденная ошибка в открытии файла: %v\n", err)
		os.Exit(1)
	}

	fileSum, isValid, err := crc.Verify(f, expectedSum)
	if err != nil {
		if errors.Is(err, crc.ErrInvalidChars) {
			fmt.Println("Ожидаемая сумма содержит недопустимые символы")
			os.Exit(1)
		}
		if errors.Is(err, crc.ErrInvalidLength) {
			fmt.Println("Ожидаемая сумма должна состоять из 8 символов")
			os.Exit(1)
		}
		fmt.Printf("Непредвиденная ошибка: %v\n", err)
		os.Exit(1)
	}
	f.Close()

	fmt.Printf("Сумма файла: %08X\n", fileSum)
	fmt.Printf("Введенная сумма: %v\n", expectedSum)
	fmt.Printf("Совпадают ли суммы: %v", isValid)
}
