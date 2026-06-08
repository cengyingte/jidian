package videowrite_normal

import (
	"container/list"
	"fmt"
	"snpack/gcv"
	"snpack/gdo/gimage"
	"snpack/gdo/gstate"
	"sync"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
)

type Handler struct {
	id      string
	det     string  //目标推流
	codec   string  //H264
	fps     float64 //25
	rec_num int
	src     chan gimage.Gimage
	dst     chan gimage.Gimage
	suspend bool
	addTime bool
}

func NewHandler(id string, det string, codec string, fps float64, src chan gimage.Gimage, dst chan gimage.Gimage, autocreat bool) *Handler {
	handler := Handler{
		id:      id,
		det:     det,
		codec:   codec,
		fps:     fps,
		suspend: true,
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

func (h *Handler) GetChan() chan gimage.Gimage {
	return h.dst
}

// func (h *Handler) send(img gimage.Gimage) {
// 	if h.dst != nil {
// 		h.dst <- img
// 	} else {
// 		img.Close()
// 	}
// }

func (h *Handler) Start() {
	h.suspend = false
}

func (h *Handler) Suspend() {
	h.suspend = true
}

func (h *Handler) SetAddTime(addTime bool) {
	h.addTime = addTime
}

func (h *Handler) task() {
	cache := list.New()
	var mux sync.Mutex
	go func() {
		for h.suspend {
			time.Sleep(time.Second)
		}
		var v *gcv.VideoWriter
		var err error
		var last_creat time.Time = time.Now().Add(-time.Hour)
		var msg gimage.Gimage
		var last_msg gimage.Gimage
		var closeFlag bool
		interval := 1000/h.fps - 1
		var width, height int
		var NowFrames int
		var waiterr int = 0
		for {
			msg = nil
			closeFlag = false
			mux.Lock()
			//清空数据,防止溢出
			// if cache.Len() > 30 {
			// 	value := cache.Remove(cache.Front())
			// 	if temp, ok := value.(gimage.Gimage); ok {
			// 		temp.Close()
			// 	} else if temp, ok := value.(bool); ok {
			// 		closeFlag = temp
			// 	}
			// 	fmt.Printf("to many %d\n", cache.Len())
			// }
			for cache.Len() > 5 {
				value := cache.Remove(cache.Front())
				if temp, ok := value.(gimage.Gimage); ok {
					temp.Close()
				} else if temp, ok := value.(bool); ok {
					closeFlag = temp
				}
				fmt.Printf("to many %d\n", cache.Len())
			}
			e := cache.Front()
			if e != nil {
				value := cache.Remove(e)
				if temp, ok := value.(gimage.Gimage); ok {
					msg = temp
				} else if temp, ok := value.(bool); ok {
					closeFlag = temp
				}
			}
			mux.Unlock()
			if closeFlag {
				if v != nil {
					v.Close()
					v = nil
				}
				if last_msg != nil {
					last_msg.Close()
					last_msg = nil
				}
				if msg != nil {
					msg.Close()
					msg = nil
				}
				break
			}
			// if msg == nil {
			// 	continue
			// }

			if (v == nil) && last_creat.Add(time.Second*10).Before(time.Now()) && msg != nil && msg.GetWidth() > 100 && msg.GetHeight() > 100 {
				width = msg.GetWidth()
				height = msg.GetHeight()
				loglog.Handler.Info("url %s ,width[%d], height[%d]", h.det, width, height)
				v, err = gcv.VideoWriterFile(h.det, h.codec, h.fps, width, height, true)
				if err != nil || v == nil || !v.IsOpened() {
					v = nil
					fmt.Printf("open err %v\n", err)
				}
				NowFrames = 0
				last_creat = time.Now()
			}
			sendtime := time.Now()
			if v != nil && v.IsOpened() && !h.suspend {
				// if v != nil {
				if (msg != nil && msg.GetType() == gstate.IMAGE_DEFAULT) || (last_msg != nil && last_msg.GetType() == gstate.IMAGE_DEFAULT) {
					if msg != nil {
						NowFrames++
						if width != msg.GetWidth() || height != msg.GetHeight() {
							// v.Close()
							// v = nil
							loglog.Handler.Warn("url %s ,width[%d] != msg.GetWidth()[%d] || height[%d] != msg.GetHeight()[%d]", h.det, width, msg.GetWidth(), height, msg.GetHeight())
							//add by xieqm 20250107
							if msg.GetWidth() > 100 && msg.GetHeight() > 100 {
								v.Close()
								v = nil
							} else {
								//*处理莫名奇妙的回调*//
								if last_msg != nil {
									if NowFrames > 30 {
										p := last_msg.GetP().(*gcv.Mat)
										err = v.Write(*p)
										if err != nil {
											v.Close()
											v = nil
										}
										//如果太久没有新的帧过来,自动断开续传推流
										waiterr++
										// if waiterr > (25 * 5) {
										if waiterr > (25 * 30) {
											v.Close()
											v = nil
										}
									}
								} else {
									v.Close()
									v = nil
								}
								msg.Close()

								//start
								runingtime := time.Since(sendtime).Milliseconds()
								wanttime := interval - float64(runingtime)
								if wanttime < 0 {
									wanttime = 0
								}
								time.Sleep(time.Millisecond * time.Duration(wanttime))
								//time.Sleep(time.Millisecond * time.Duration(interval))

								//*end*//
							}
							continue
							//end 20250107
						} else {
							if NowFrames > 30 {
								p := msg.GetP().(*gcv.Mat)
								err = v.Write(*p)
								if err != nil {
									v.Close()
									v = nil
								}
							}
						}
						// gcv.IMWrite(fmt.Sprintf("%d.jpg", h.rec_num), *p)
					} else if last_msg != nil {
						NowFrames++
						if NowFrames > 30 {
							p := last_msg.GetP().(*gcv.Mat)
							err = v.Write(*p)
							if err != nil {
								v.Close()
								v = nil
							}
							//如果太久没有新的帧过来,自动断开续传推流
							waiterr++
							// if waiterr > (25 * 5) {
							if waiterr > (25 * 30) { //延迟30s断开
								v.Close()
								v = nil
							}
						}
					}
				}
			}
			if msg != nil {
				if last_msg != nil {
					last_msg.Close()
					last_msg = nil
				}
				last_msg = msg
				waiterr = 0
			}

			//start
			runingtime := time.Since(sendtime).Milliseconds()
			wanttime := interval - float64(runingtime)
			if wanttime < 0 {
				wanttime = 0
			}
			time.Sleep(time.Millisecond * time.Duration(wanttime))
			//time.Sleep(time.Millisecond * time.Duration(interval))
		}
	}()

	for {
		if h.src == nil {
			break
		}
		img, ok := <-h.src
		if ok {
			if img.IsBig() {
				if h.dst != nil {
					h.dst <- img
				} else {
					img.Close()
				}
				continue
			}
			h.rec_num++
			if !h.suspend {
				//没有被挂起
				mux.Lock()
				if h.dst == nil {
					if !img.IsEmpty() {
						cache.PushBack(img)
					} else {
						img.Close()
					}
				} else {
					if !img.IsEmpty() {
						cache.PushBack(img.Clone())
					}
				}
				//测试内存
				// if h.dst == nil {
				// 	img.Close()
				// }
				mux.Unlock()
			}
			// h.send(img)
			if h.dst != nil {
				h.dst <- img
			}
		} else {
			//通知关闭
			mux.Lock()
			cache.PushBack(bool(true))
			mux.Unlock()
			break
		}
	}
}
