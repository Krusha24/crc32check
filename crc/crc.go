package crc

const initValue uint32 = 0xFFFFFFFF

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
