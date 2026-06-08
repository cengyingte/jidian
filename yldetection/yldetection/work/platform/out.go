package platform

func PushList(d *PushPara) {
	if handler.post_chan != nil && len(handler.post_chan) < max_post {
		handler.post_chan <- *d
	}
	if handler2.post_chan != nil && len(handler2.post_chan) < max_post {
		handler2.post_chan <- *d
	}
}
