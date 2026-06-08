package imagenormal

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"snpack/gcv"
	"snpack/gdo/gstate"
	"sync"
	"time"
)

var freeType *gcv.FreeType2 = nil

func init() {
	path := pathGet()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Printf("imagenormal init err %v!!!!\n", err)
		return
	}
	newFreeType := gcv.NewFreeType2()
	freeType = &newFreeType
	freeType.LoadFontData(path, 0)
	fmt.Printf("imagenormal init ok!!!!\n")
}

type ImageDevice struct {
	p       *gcv.Mat
	d, w, h int
	value   gstate.Image_Value
	// v       Image_Type
	saveFile string
	t        time.Time

	bigFlag    bool //大图
	sourceByte []byte
}

// 释放
func (img *ImageDevice) Close() error {
	if img.p != nil {
		img.p.Close()
		img.p = nil
	}
	return nil
}

func (img *ImageDevice) GetIndex() string {
	return fmt.Sprintf("%dx%dx%d", img.d, img.w, img.h)
}

func (img *ImageDevice) GetDevice() int {
	return img.d
}

func (img *ImageDevice) GetWidth() int {
	return img.w
}

func (img *ImageDevice) GetHeight() int {
	return img.h
}

func (img *ImageDevice) GetType() gstate.Image_Type {
	return gstate.IMAGE_DEFAULT
}

func (img *ImageDevice) GetValue() gstate.Image_Value {
	return img.value
}

func (img *ImageDevice) SetValue(value gstate.Image_Value) {
	img.value = value
}

func (img *ImageDevice) GetPtr() any {
	if img.p == nil {
		return nil
	}
	return img.p.Ptr_V2()
	// return nil
}

func (img *ImageDevice) GetP() any {
	return img.p
	// return nil
}

func (img *ImageDevice) Clone() any {
	img2 := ImageDevice{
		w:        img.w,
		h:        img.h,
		d:        img.d,
		t:        img.t,
		saveFile: img.saveFile,
	}
	if img.p != nil {
		p := img.p.Clone()
		img2.p = &p
	}
	return &img2
}
func (img *ImageDevice) Line(pt1 image.Point, pt2 image.Point, c color.RGBA, thickness int) {
	if img.p == nil {
		return
	}
	gcv.Line(img.p, pt1, pt2, c, thickness)
}

func (img *ImageDevice) Rectangle(r image.Rectangle, c color.RGBA, thickness int) {
	if img.p == nil {
		return
	}
	gcv.Rectangle(img.p, r, c, thickness)
}

var mu sync.Mutex

func (img *ImageDevice) PutText(text string, org image.Point, fontFace int, fontScale float64, c color.RGBA, thickness int, fontHeight int) {
	if img.p == nil {
		return
	}
	if freeType != nil {
		mu.Lock()
		ret := freeType.PutText(img.p, text,
			org, fontHeight, c, thickness, gcv.LineAA, true)
		mu.Unlock()
		if ret == 0 {
			return
		}
	}
	gcv.PutText(img.p, text,
		org,
		gcv.HersheyFont(fontFace), fontScale, c, thickness)
}

func (img *ImageDevice) PutTextNoFont(text string, org image.Point, fontFace int, fontScale float64, c color.RGBA, thickness int, fontHeight int) {
	if img.p == nil {
		return
	}
	gcv.PutText(img.p, text,
		org,
		gcv.HersheyFont(fontFace), fontScale, c, thickness)
}

func (img *ImageDevice) GetTime() time.Time {
	return img.t
}

func (img *ImageDevice) SaveImage(saveFile string) {
	if img.p == nil {
		return
	}
	if img.saveFile == "" || saveFile != img.saveFile {
		img.saveFile = saveFile
	}
	if img.saveFile != "" {
		if _, err := os.Stat(img.saveFile); os.IsNotExist(err) {
			if len(img.sourceByte) > 0 {
				os.WriteFile(img.saveFile, img.sourceByte, 0x666)
			} else {
				gcv.IMWrite(img.saveFile, *img.p)
			}
		}
	}
}

func (img *ImageDevice) GetJpge() ([]byte, error) {
	if img.p == nil {
		return []byte{}, fmt.Errorf("p is nil")
	}
	if len(img.sourceByte) > 0 {
		return img.sourceByte, nil
	}
	return gcv.IMEncode(gcv.JPEGFileExt, *img.p)
}

func (img *ImageDevice) ReloadPtr(p any) error {
	if p == nil {
		return fmt.Errorf("input p is nil")
	}
	if ptr, ok := p.(*gcv.Mat); ok {
		if img.p != nil {
			img.p.Close()
			img.p = nil
		}
		img.p = ptr
		img.w = img.p.Cols()
		img.h = img.p.Rows()
	}
	return nil
}

func (img *ImageDevice) IsEmpty() bool {
	if img.p == nil {
		return true
	}
	return img.p.Empty()
}

func (img *ImageDevice) IsBig() bool {
	return img.bigFlag
}

func (img *ImageDevice) GetJpgeSize(w, h int) ([]byte, error) {
	if img.p == nil {
		return []byte{}, fmt.Errorf("p is nil")
	}
	if len(img.sourceByte) > 0 {
		return img.sourceByte, nil
	}
	resizedImg := gcv.NewMat()
	defer resizedImg.Close() // 确保释放资源

	gcv.Resize(*img.p, &resizedImg, image.Point{X: w, Y: h}, 0, 0, gcv.InterpolationLinear)

	return gcv.IMEncode(gcv.JPEGFileExt, resizedImg)
}
