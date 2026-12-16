package crc

import (
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckSum(t *testing.T) {
	tests := []struct {
		name string
		in   string
		out  uint32
	}{
		{
			name: "Пустые данные",
			in:   "",
			out:  0x00000000,
		},
		{
			name: "123456789",
			in:   "123456789",
			out:  0xCBF43926,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testSum := Checksum([]byte(tc.in))
			if tc.out != testSum {
				t.Errorf("HEX код отличается от ожидаемоего. In: %s, Out: %08X, ожидаемый Out: %08X", tc.in, testSum, tc.out)
			}
		})
	}
}

func TestCheckSumHash(t *testing.T) {
	tests := []struct {
		name string
		in   string
		out  uint32
	}{
		{
			name: "123",
			in:   "123",
			out:  crc32.ChecksumIEEE([]byte("123")),
		},
		{
			name: "Привет, мир",
			in:   "Привет, мир",
			out:  crc32.ChecksumIEEE([]byte("Привет, мир")),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testSum := Checksum([]byte(tc.in))
			if tc.out != testSum {
				t.Errorf("HEX код отличается от ожидаемоего из библиотеки hash/crc32. In: %s, Out: %08X, ожидаемый Out: %08X", tc.in, testSum, tc.out)
			}
		})
	}
}

func TestUpdateSplit(t *testing.T) {

	data := []byte("123456789")

	for k := range len(data) + 1 {
		acc := initValue
		acc = update(acc, data[:k])
		acc = update(acc, data[k:])
		acc = acc ^ initValue

		sum := crc32.ChecksumIEEE(data)
		if acc != sum {
			t.Errorf("Проверка суммы по отрезкам работает неккоректно, ожидали: %08X, получили: %08X, k = %v", sum, acc, k)
		}
	}

}

func TestChecksumReader(t *testing.T) {
	tests := []struct {
		name    string
		bufSize int
		in      string
		out     uint32
		err     error
	}{
		{
			name:    "BufSize-1",
			bufSize: 1,
			in:      "123456789",
			out:     0xCBF43926,
			err:     nil,
		},
		{
			name:    "BufSize-4",
			bufSize: 4,
			in:      "123456789",
			out:     0xCBF43926,
			err:     nil,
		},
		{
			name:    "BufSize-5",
			bufSize: 5,
			in:      "123456789",
			out:     0xCBF43926,
			err:     nil,
		},
		{
			name:    "BufSize-9",
			bufSize: 9,
			in:      "123456789",
			out:     0xCBF43926,
			err:     nil,
		},
		{
			name:    "BufSize-64",
			bufSize: 64,
			in:      "123456789",
			out:     0xCBF43926,
			err:     nil,
		},
		{
			name:    "BufSize-100",
			bufSize: 100,
			in:      "123456789",
			out:     0xCBF43926,
			err:     nil,
		},
		{
			name:    "BufSize-0",
			bufSize: 0,
			in:      "123456789",
			out:     0,
			err:     ErrInvalidBlockSize,
		},
		{
			name:    "BufSize-negativeSize",
			bufSize: -1,
			in:      "123456789",
			out:     0,
			err:     ErrInvalidBlockSize,
		},
		{
			name:    "BufSize-4-zero-input",
			bufSize: 4,
			in:      "",
			out:     0,
			err:     nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.in)
			sum, err := ChecksumReader(r, tc.bufSize)
			if !errors.Is(err, tc.err) {
				t.Fatalf("Ожидали ошибку: %v, а получили: %v", tc.err, err)
			}

			if sum != tc.out {
				t.Errorf("Проверка суммы Reader работает неккоректно, ожидали: %08X, получили: %08X, bufSize = %v", tc.out, sum, tc.bufSize)
			}
		})
	}
}

func createTempFile(b *testing.B) string {
	b.Helper()
	path := filepath.Join(b.TempDir(), "benchmark-test.txt")
	err := os.WriteFile(path, make([]byte, 10<<20), 0644)
	if err != nil {
		b.Fatalf("Не удалось создать тестовый файл: %v", err)
	}
	return path
}
func BenchmarkWholeFile(b *testing.B) {
	path := createTempFile(b)
	for b.Loop() {
		data, err := os.ReadFile(path)
		if err != nil {
			b.Fatalf("Непредвиденная ошибка: %v", err)
		}
		Checksum(data)
	}
}
func BenchmarkBlocks(b *testing.B) {
	path := createTempFile(b)

	for b.Loop() {
		f, err := os.Open(path)
		if err != nil {
			b.Fatalf("Непредвиденная ошибка: %v", err)
		}
		if _, err := ChecksumReader(f, 64*1024); err != nil {
			b.Fatalf("Ошибка расчёта контрольной суммы: %v", err)
		}
		f.Close()
	}
}
