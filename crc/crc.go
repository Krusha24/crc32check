package crc

import (
	"errors"
	"io"
)

const initValue uint32 = 0xFFFFFFFF

var ErrInvalidBlockSize = errors.New("block size can't be less than one")

func Checksum(data []byte) uint32 {
	acc := initValue

	acc = update(acc, data)

	return acc ^ initValue
}

func update(acc uint32, data []byte) uint32 {
	for _, b := range data {
		acc = acc ^ uint32(b)
		for range 8 {
			acc = crcStep(acc)
		}
	}
	return acc
}

func ChecksumReader(r io.Reader, blockSize int) (uint32, error) {
	if blockSize < 1 {
		return 0, ErrInvalidBlockSize
	}

	buf := make([]byte, blockSize)

	acc := initValue

	for {
		n, err := r.Read(buf)
		if n > 0 {
			acc = update(acc, buf[:n])
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return 0, err
		}
	}

	return acc ^ initValue, nil
}
