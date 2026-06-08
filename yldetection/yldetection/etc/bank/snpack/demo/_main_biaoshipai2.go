package main

import (
	"fmt"
	"snpack/gcv"
	"time"
)

func convert(input string, output string) {
	srcImg := gcv.IMRead(input, gcv.IMReadUnchanged)
	defer srcImg.Close()

	gray := gcv.NewMat()
	defer gray.Close()

	edge := gcv.NewMat()
	defer edge.Close()

	plines := gcv.NewMat()
	defer plines.Close()

	binImg := gcv.NewMat()
	defer binImg.Close()

	// pts := gcv.NewMat()
	// defer pts.Close()

	//灰度化
	gcv.CvtColor(srcImg, &gray, gcv.ColorBGRToGray)
	gcv.IMWrite("./lib/out_hui.jpg", gray)

	// gcv.Threshold(srcImg, &binImg, 100, 200, gcv.ThresholdBinary)
	// gcv.IMWrite("./lib/out_er.jpg", binImg)

	//找轮廓
	// contours := gcv.FindContours(gray, gcv.RetrievalExternal, gcv.ChainApproxSimple)
	// if len(contours) != 0 {
	// 	fmt.Println("contours : ", contours)
	// }

	// for i := 0; i < len(contours); i++ {
	// 	rect := gcv.MinAreaRect(contours[i])
	// 	gcv.BoxPoints(rect, &pts)
	// 	angle := rect.Angle
	// 	fmt.Println("angle : ", angle)

	// 	// pts.Rows()
	// }
	gcv.Threshold(gray, &binImg, 0, 255, gcv.ThresholdBinary)
	gcv.IMWrite("./lib/out_er.jpg", binImg)

	gcv.Canny(gray, &edge, 50, 200)
	gcv.IMWrite("./lib/out_edge.jpg", edge)

	// gcv.HoughLines(edge,&plines,1,)
	// gcv.WarpAffine()
}

func main() {
	fmt.Println("gcv")
	// for i := 0; i < 10; i++ {
	// 	time.Sleep(time.Second)
	// }
	//2239,835,2487,1095
	//1135,154,1640,596]
	convert("./lib/out1.jpg", "./lib/out_end.jpg")
	time.Sleep(time.Second)
	// mat := gcv.IMRead("./lib/test.jpg", gcv.IMReadUnchanged)
	// defer mat.Close()
	// mat1 := mat.Region(image.Rectangle{
	// 	Max: image.Point{1640, 596},
	// 	Min: image.Point{1135, 154},
	// })
	// defer mat1.Close()
	// gcv.IMWrite("./lib/out1.jpg", mat1)

	// mat2 := gcv.NewMat()
	// defer mat2.Close()

	// gcv.Canny(mat1, &mat2, 30, 120)
	// // gcv.CvtColor(mat1, &mat2, gcv.ColorBGRToGray)
	// gcv.IMWrite("./lib/out2.jpg", mat2)

	// contours := gcv.FindContours(mat2, gcv.RetrievalExternal, gcv.ChainApproxSimple)
	// fmt.Println("contours : ", contours)
	// white := color.RGBA{255, 0, 0, 0}
	// gcv.DrawContours(&mat1, contours, -1, white, 2)
	// gcv.IMWrite("./lib/out1_1.jpg", mat1)

	// gcv.MinAreaRect(contours)

	// // gcv.Canny(mat)
	// dst := gcv.NewMat()
	// defer dst.Close()
	// gcv.Flip(mat, &dst, -1)
	// gcv.IMWrite("./lib/out.jpg", dst)
}
