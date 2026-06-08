package gimage

import (
	"image"
	"image/color"
	"snpack/gdo/gstate"
	"time"
)

type Gimage interface {
	Close() error
	GetIndex() string
	GetDevice() int
	GetWidth() int
	GetHeight() int
	GetType() gstate.Image_Type
	Clone() any
	GetValue() gstate.Image_Value
	SetValue(gstate.Image_Value)
	GetPtr() any
	GetP() any
	Line(pt1 image.Point, pt2 image.Point, c color.RGBA, thickness int)
	Rectangle(image.Rectangle, color.RGBA, int)
	PutText(string, image.Point, int, float64, color.RGBA, int, int)
	PutTextNoFont(string, image.Point, int, float64, color.RGBA, int, int)
	GetTime() time.Time
	SaveImage(string)
	GetJpge() ([]byte, error)
	GetJpgeSize(int, int) ([]byte, error)
	ReloadPtr(any) error
	IsEmpty() bool
	IsBig() bool
}

const Gimage_Cache = 5
