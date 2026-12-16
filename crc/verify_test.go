package crc

import (
	"errors"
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
