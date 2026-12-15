package crc

import (
	"errors"
	"strconv"
	"unicode/utf8"
)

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
