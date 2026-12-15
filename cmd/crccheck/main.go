package main

import (
	"bufio"
	"crc32check/crc"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Введите строку: ")
	scanner.Scan()

	sum := crc.Checksum(scanner.Bytes())

	fmt.Printf("Контрольная сумма строки: %08X", sum)
}
