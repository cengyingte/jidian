package upCamera

import "time"

var ch chan struct{}

func Run() {
	ch = make(chan struct{}, 1)

	upDuration := time.Hour
	upDelay := time.NewTimer(time.Second)
	defer upDelay.Stop()

	for {
		select {
		case <-upDelay.C:
			upDelay.Reset(upDuration)
			All_UP()
		case <-ch:
			upDelay.Reset(upDuration)
			All_UP()
		}
	}
}

//立即更新
func Up_rightNow() {
	if ch != nil && len(ch) < 1 {
		ch <- struct{}{}
	}
}
