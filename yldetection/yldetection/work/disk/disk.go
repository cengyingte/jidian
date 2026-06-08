package disk

import (
	"io"
	"os"
)

func savejpg() {
	// image.Decode()
	// image.Encode
	// img := image.NewRGBA(image.Rect(0, 0, 300, 300))
	// // img.
	// jpeg.Encode(b, img, nil)
	// gcv.IMRead()

}

// 文件拷贝
func Filecopy(src, dstPath, dstName string) (int64, error) {

	source, err := os.Open(src)
	if err != nil {
		//fmt.Println("copy open is err", err)
		return 0, err
	}
	defer source.Close()

	if _, err := os.Stat(dstPath); os.IsNotExist(err) {
		//创建目录
		os.MkdirAll(dstPath, os.ModePerm)
	}

	destination, err := os.Create(dstName)

	if err != nil {
		//fmt.Println("copy Create is err", err)
		return 0, err
	}
	defer destination.Close()
	nBytes, err := io.Copy(destination, source)
	return nBytes, err
}
