package gvideo

import (
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
)

type Gvideo interface {
	Close() error
	GetPara() string
	SetOther(gstate.Video_Type, interface{})
	GetOthers() map[gstate.Video_Type]interface{}
	GetOther(gstate.Video_Type) (interface{}, bool)
	GetAuto() bool
	Start() //阻塞
	GetChan() chan gimage.Gimage
}
