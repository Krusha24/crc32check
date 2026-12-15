package crc

const poly = 0xEDB88320 // poly - cтандартный полином CRC-32 (IEEE 802.3) в отражённой форме 0xEDB88320

func crcStep(crc uint32) uint32 {

	lastBit := crc & 1
	crc = crc >> 1
	if lastBit == 1 {
		crc = crc ^ poly
	}
	return crc
}
