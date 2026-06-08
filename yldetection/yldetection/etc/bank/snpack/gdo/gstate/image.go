package gstate

import "time"

type Image_Type int

const (
	IMAGE_DEFAULT Image_Type = 0
	IMAGE_NVIDIA  Image_Type = 1
	// IMAGE_SUNNENG Image_Type = 2
	IMAGE_ORIN Image_Type = 3
)

type Image_Objetc struct {
	T time.Time
	// Object []byte
	Object string
	All    any
}

// 用来保存每个节点的数据
type Image_Value map[string]Image_Objetc
