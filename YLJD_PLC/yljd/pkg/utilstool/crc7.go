package utilstool

func Crc_7(rdata []byte) byte {
	var crc byte = 0
	length := len(rdata)
	for i := 0; i < length; i++ {
		crc ^= rdata[i]
		for j := 0; j < 8; j++ {
			if crc&0x80 != 0 {
				crc = (crc << 1) ^ 0x12 // 0x12 = 0x09<<(8-7)
			} else {
				crc = crc << 1
			}
		}
	}
	return crc >> 1
}
