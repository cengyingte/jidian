package main

import (
	"fmt"
	"snpack/sun/tineng"
	"time"
)

func main() {
	tineng.InitSo()

	tineng.Start("ff")
	var count int
	for {
		c := tineng.GetCount()
		fmt.Println("c : ", c)
		count++
		if count > 20 {
			break
		}
		time.Sleep(time.Second)
	}
	errmsg := tineng.GetErrorMessage()
	fmt.Println("errmsg : ", errmsg)
	tineng.Stop()
}
