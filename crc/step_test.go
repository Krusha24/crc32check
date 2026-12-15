package crc

import "testing"

func TestCrcStep(t *testing.T) {
	tests := []struct {
		name string
		in   uint32
		out  uint32
	}{
		{
			name: "0x1",
			in:   0x1,
			out:  0xEDB88320,
		},
		{
			name: "0x2",
			in:   0x2,
			out:  0x1,
		},
		{
			name: "0x3",
			in:   0x3,
			out:  0xEDB88321,
		},
		{
			name: "0x6",
			in:   0x6,
			out:  0x3,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testOut := crcStep(tc.in)
			testOutAmd := crcStepAsm(tc.in)
			if tc.out != testOut {
				t.Errorf("Go: HEX код отличается от ожидаемоего. In: %08X, Out: %08X, ожидаемый Out: %08X", tc.in, testOut, tc.out)
			}
			if tc.out != testOutAmd {
				t.Errorf("Amd64: HEX код отличается от ожидаемоего. In: %08X, Out: %08X, ожидаемый Out: %08X", tc.in, testOutAmd, tc.out)
			}

			if testOut != testOutAmd {
				t.Fatalf("Код ассемблера и обычный отличаются в выводе: amd(%08X) - go(%08X)", testOutAmd, testOut)
			}
		})
	}
}
