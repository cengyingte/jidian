package main

import (
	"fmt"
	"yldetection/work/zlm"
)

func main() {
	ok := zlm.ZlmGetIsMediaOnline("live", "stream")
	fmt.Println("ok : ", ok)
}
