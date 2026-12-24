package crc

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseExpected(t *testing.T) {
	tests := []struct {
		name string
		in   string
		out  uint32
		err  error
	}{
		{
			name: "CBF43926",
			in:   "CBF43926",
			out:  0xCBF43926,
			err:  nil,
		},
		{
			name: "cbf43926",
			in:   "cbf43926",
			out:  0xCBF43926,
			err:  nil,
		},
		{
			name: "CBF4392",
			in:   "CBF4392",
			out:  0,
			err:  ErrInvalidLength,
		},
		{
			name: "CBF439260",
			in:   "CBF439260",
			out:  0,
			err:  ErrInvalidLength,
		},
		{
			name: "CBF4392G",
			in:   "CBF4392G",
			out:  0,
			err:  ErrInvalidChars,
		},
		{
			name: "Empty",
			in:   "",
			out:  0,
			err:  ErrInvalidLength,
		},
		{
			name: "ЯЯЯЯ",
			in:   "ЯЯЯЯ",
			out:  0,
			err:  ErrInvalidLength,
		},
		{
			name: "ЯЯЯЯЯЯЯЯ",
			in:   "ЯЯЯЯЯЯЯЯ",
			out:  0,
			err:  ErrInvalidChars,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			outParse, err := ParseExpected(tc.in)
			if !errors.Is(err, tc.err) {
				t.Fatalf("Ожидали ошибку: %v, а получили: %v", tc.err, err)
			}

			if outParse != tc.out {
				t.Errorf("Ожидали число: %v, а получили: %v", tc.out, outParse)
			}

		})
	}

}

func TestVerify(t *testing.T) {
	tests := []struct {
		name       string
		in         string
		out        uint32
		isValid    bool
		wantUnread int
		err        error
	}{
		{
			name:       "CBF43926",
			in:         "CBF43926",
			out:        0xCBF43926,
			isValid:    true,
			wantUnread: 0,
			err:        nil,
		},
		{
			name:       "cbf43926",
			in:         "cbf43926",
			out:        0xCBF43926,
			isValid:    true,
			wantUnread: 0,
			err:        nil,
		},
		{
			name:       "CBF43928",
			in:         "CBF43928",
			out:        0xCBF43926,
			isValid:    false,
			wantUnread: 0,
			err:        nil,
		},
		{
			name:       "CBF4392",
			in:         "CBF4392",
			out:        0,
			isValid:    false,
			wantUnread: 9,
			err:        ErrInvalidLength,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader("123456789")
			sum, isValid, err := Verify(r, tc.in)
			if sum != tc.out {
				t.Errorf("Ожидали сумму %08X, а получили: %08X", tc.out, sum)
			}

			if isValid != tc.isValid {
				t.Errorf("Ожидали флаг %v, а получили: %v", tc.isValid, isValid)
			}

			if !errors.Is(err, tc.err) {
				t.Errorf("Ожидали ошибку %v, а получили: %v", tc.err, err)
			}

			if r.Len() != tc.wantUnread {
				t.Errorf("Ошибка в порядке функции. В reader ожидалось %v, а получили: %v", tc.wantUnread, r.Len())
			}
		})
	}
}

func verifyFile(t *testing.T, data []byte, path string, want string) (uint32, bool) {
	t.Helper()
	err := os.WriteFile(path, data, 0644)
	if err != nil {
		t.Fatalf("Не удалось создать тестовый файл: %v", err)
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("Не удалось открыть тестовый файл: %v", err)
	}

	fileSum, isValid, err := Verify(f, want)
	f.Close()
	if err != nil {
		t.Fatalf("Непредвиденная ошибка при проверки контрольных сумм: %v", err)
	}

	return fileSum, isValid
}

func TestScenario(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scenario-test.txt")

	want := "CBF43926"
	fileSum, isValid := verifyFile(t, []byte("123456789"), path, want)
	if !isValid {
		t.Fatalf("Контрольные суммы не совпадают, ожидали - %v, а получили - %08X", want, fileSum)
	}

	fileSum, isValid = verifyFile(t, []byte("123456788"), path, want)
	if isValid {
		t.Fatalf("Контрольные суммы совпадают, хотя не должны. Ожидали - %v, а получили - %08X", want, fileSum)
	}

	want = "CBF43928"
	fileSum, isValid = verifyFile(t, []byte("123456789"), path, want)
	if isValid {
		t.Fatalf("Контрольные суммы совпадают, хотя не должны. Ожидали - %v, а получили - %08X", want, fileSum)
	}

	if fileSum != 0xCBF43926 {
		t.Fatalf("Значения контрольных сумм не совпадают, хотя должны. Ожидали - %08X, а получили - %08X", 0xCBF43926, fileSum)
	}
}
