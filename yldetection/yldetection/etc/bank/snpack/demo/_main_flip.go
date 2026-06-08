package main

import (
	"fmt"
	"snpack/gcv"
)

func main() {
	fmt.Println("gcv")
	mat := gcv.IMRead("./lib/test.jpg", gcv.IMReadUnchanged)
	dst := gcv.NewMat()
	gcv.Flip(mat, &dst, -1)
	gcv.IMWrite("./lib/out.jpg", dst)
}
