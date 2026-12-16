package crc

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

const bufferSize = 64 * 1024

var (
	ErrInvalidLength = errors.New("invalid length")
	ErrInvalidChars  = errors.New("invalid characters")
)

func ParseExpected(s string) (uint32, error) {
	if utf8.RuneCountInString(s) != 8 {
		return 0, ErrInvalidLength
	}
	parsedS, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, ErrInvalidChars
	}

	return uint32(parsedS), nil
}

func Verify(r io.Reader, expected string) (uint32, bool, error) {
	expectedSum, err := ParseExpected(strings.TrimSpace(expected))
	if err != nil {
		return 0, false, err
	}

	fileSum, err := ChecksumReader(r, bufferSize)
	if err != nil {
		return 0, false, err
	}

	if expectedSum == fileSum {
		return fileSum, true, nil
	}

	return fileSum, false, nil
}
