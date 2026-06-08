package app

// func TestAll(t *testing.T) {
// 	var num int = 4
// 	msg := make([]byte, 0)
// 	msg = append(msg, d_start_frame)
// 	msg = append(msg, []byte{0x00, 0x00, 0x00, 0x00, 0x00}...)
// 	msg = append(msg, []byte{0x06, 0x01, 0x0a, 0xff, 0xff}...)
// 	msg = append(msg, 0xff)
// 	if num <= 0 || num > 4 {
// 		//假设为0控制所有
// 		//10101010
// 		msg = append(msg, 0x55)
// 	} else {
// 		var temp byte = 0x00
// 		for i := 0; i < num*2; i++ {
// 			if i%2 == 0 {
// 				temp = temp | (1 << i)
// 			}
// 		}
// 		msg = append(msg, temp)
// 	}
// 	msg = append(msg, d_end_frame)

// 	fmt.Printf("\n%02x\n", msg)
// }

// func TestOne(t *testing.T) {
// 	var num int = 1
// 	msg := make([]byte, 0)
// 	msg = append(msg, d_start_frame)
// 	msg = append(msg, []byte{0x00, 0x00, 0x00, 0x00, 0x00}...)
// 	msg = append(msg, []byte{0x06, 0x01, 0x05, 0x00, 0x1e}...)
// 	msg = append(msg, []byte{0x00, 0x00}...)
// 	msg = append(msg, d_end_frame)
// 	msg[10] = msg[10] + byte(num*2-1)

// 	msg2 := make([]byte, len(msg))
// 	copy(msg2, msg)
// 	msg2[10] = msg2[10] - 1
// 	msg2[11] = 0xff

// 	fmt.Printf("\n%02x\n", msg)
// 	fmt.Printf("\n%02x\n", msg2)
// }
