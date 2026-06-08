package imagenormal

import (
	"snpack/gcv"
	"snpack/gdo/gstate"
	"time"
)

// 新建
func NewImage(w, h, device int) *ImageDevice {
	img := ImageDevice{
		w:     w,
		h:     h,
		d:     device,
		t:     time.Now(),
		value: make(gstate.Image_Value),
	}

	p := gcv.NewMatWithSize(h, w, gcv.MatTypeCV8UC3)
	img.p = &p

	return &img
}

func NewImageFromGcv(g *gcv.Mat, device int) *ImageDevice {
	img := ImageDevice{
		w:     g.Cols(),
		h:     g.Rows(),
		d:     device,
		t:     time.Now(),
		value: make(gstate.Image_Value),
	}
	img.p = g

	return &img
}

func NewImageFromGcvWithdata(g *gcv.Mat, device int, key, value string) *ImageDevice {
	img := ImageDevice{
		w:     g.Cols(),
		h:     g.Rows(),
		d:     device,
		t:     time.Now(),
		value: make(gstate.Image_Value),
	}
	img.p = g

	img.value[key] = gstate.Image_Objetc{Object: value}

	return &img
}

func NewImageNoPoint(w, h, device int) *ImageDevice {
	img := ImageDevice{
		w:     w,
		h:     h,
		d:     device, //-1
		t:     time.Now(),
		value: make(gstate.Image_Value),
	}

	img.p = nil

	return &img
}

func NewImageFromGcvWithdataBig(g *gcv.Mat, device int, key, value string, big bool, t int64, source []byte) *ImageDevice {
	img := ImageDevice{
		w: g.Cols(),
		h: g.Rows(),
		d: device,
		// t:       time.Now(),
		value:      make(gstate.Image_Value),
		bigFlag:    big,
		sourceByte: source,
	}
	img.p = g

	img.value[key] = gstate.Image_Objetc{Object: value}

	if t == 0 {
		img.t = time.Now()
	} else {
		img.t = time.Unix(t, 0)
	}

	return &img
}

func NewImageFromGcvWithdataBigMap(g *gcv.Mat, device int, mmm map[string]string, big bool, t int64, source []byte) *ImageDevice {
	img := ImageDevice{
		w: g.Cols(),
		h: g.Rows(),
		d: device,
		// t:       time.Now(),
		value:      make(gstate.Image_Value),
		bigFlag:    big,
		sourceByte: source,
	}
	img.p = g

	for key, value := range mmm {
		img.value[key] = gstate.Image_Objetc{Object: value}
	}

	if t == 0 {
		img.t = time.Now()
	} else {
		img.t = time.Unix(t, 0)
	}

	return &img
}
