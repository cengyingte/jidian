package videoorin

import (
	"snpack/gdo/gimage"
)

type WirteHandler struct {
	id      string
	det     string  //目标推流
	codec   string  //H264
	fps     float64 //25
	rec_num int
	src     chan gimage.Gimage
	dst     chan gimage.Gimage
	suspend bool
}

func NewHandler(id string, det string, codec string, fps float64, src chan gimage.Gimage, dst chan gimage.Gimage, autocreat bool) *WirteHandler {
	handler := WirteHandler{
		id:    id,
		det:   det,
		codec: codec,
		fps:   fps,
	}
	handler.src = src
	if dst != nil {
		handler.dst = dst
	} else {
		if autocreat {
			handler.dst = make(chan gimage.Gimage, gimage.Gimage_Cache)
		}
	}
	if fps <= 0 {
		fps = 25
		handler.fps = fps
	}

	go handler.task()

	return &handler
}

func (h *WirteHandler) GetChan() chan gimage.Gimage {
	return h.dst
}

func (h *WirteHandler) Start() {
	h.suspend = false
}

func (h *WirteHandler) Suspend() {
	h.suspend = true
}

// func (h *WirteHandler) task() {
// 	cache := list.New()
// 	var mux sync.Mutex
// 	go func() {
// 		var v *gcv.VideoWriter
// 		var err error
// 		var last_creat time.Time = time.Now().Add(-time.Hour)
// 		var msg gimage.Gimage
// 		var last_msg gimage.Gimage
// 		var closeFlag bool
// 		interval := 1000/h.fps - 1
// 		var width, height int
// 		for {
// 			msg = nil
// 			closeFlag = false
// 			mux.Lock()
// 			e := cache.Front()
// 			if e != nil {
// 				value := cache.Remove(e)
// 				if v, ok := value.(gimage.Gimage); ok {
// 					msg = v
// 				} else if v, ok := value.(bool); ok {
// 					closeFlag = v
// 				}
// 			}
// 			mux.Unlock()
// 			if closeFlag {
// 				if v != nil {
// 					v.Close()
// 					v = nil
// 				}
// 				if last_msg != nil {
// 					last_msg.Close()
// 					last_msg = nil
// 				}
// 				if msg != nil {
// 					msg.Close()
// 					msg = nil
// 				}
// 				break
// 			}
// 			// if msg == nil {
// 			// 	continue
// 			// }

// 			if (v == nil) && last_creat.Add(time.Second*10).Before(time.Now()) && msg != nil {
// 				width = msg.GetWidth()
// 				height = msg.GetHeight()
// 				v, err = gcv.VideoWriterFile(h.det, h.codec, h.fps, width, height, true)
// 				if err != nil {
// 					v = nil
// 					fmt.Printf("open err %v\n", err)
// 				}
// 				last_creat = time.Now()
// 			}
// 			if v != nil && !h.suspend {
// 				// if v != nil {
// 				if (msg != nil && msg.GetType() == gstate.IMAGE_DEFAULT) || (last_msg != nil && last_msg.GetType() == gstate.IMAGE_DEFAULT) {
// 					if msg != nil {
// 						if width != msg.GetWidth() || height != msg.GetHeight() {
// 							v.Close()
// 							v = nil
// 						} else {
// 							p := msg.GetP().(*gcv.Mat)
// 							err = v.Write(*p)
// 							if err != nil {
// 								v.Close()
// 								v = nil
// 							}
// 						}
// 						// gcv.IMWrite(fmt.Sprintf("%d.jpg", h.rec_num), *p)
// 					} else if last_msg != nil {
// 						p := last_msg.GetP().(*gcv.Mat)
// 						err = v.Write(*p)
// 						if err != nil {
// 							v.Close()
// 							v = nil
// 						}
// 					}
// 				}
// 			}
// 			if msg != nil {
// 				if last_msg != nil {
// 					last_msg.Close()
// 					last_msg = nil
// 				}
// 				last_msg = msg
// 			}

// 			time.Sleep(time.Millisecond * time.Duration(interval))
// 		}
// 	}()

// 	for {
// 		if h.src == nil {
// 			break
// 		}
// 		img, ok := <-h.src
// 		if ok {
// 			h.rec_num++
// 			if !h.suspend {
// 				//没有被挂起
// 				mux.Lock()
// 				if h.dst == nil {
// 					cache.PushBack(img)
// 				} else {
// 					cache.PushBack(img.Clone())
// 				}
// 				mux.Unlock()
// 			}
// 			// h.send(img)
// 			if h.dst != nil {
// 				h.dst <- img
// 			}
// 		} else {
// 			//通知关闭
// 			mux.Lock()
// 			cache.PushBack(bool(true))
// 			mux.Unlock()
// 			break
// 		}
// 	}
// }
