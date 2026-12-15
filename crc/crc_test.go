package crc

import (
	"hash/crc32"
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
