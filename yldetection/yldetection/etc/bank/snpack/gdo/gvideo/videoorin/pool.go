package videoorin

import (
	"fmt"
	"sync"

	"github.com/gogf/gf/container/gpool"
)

var poll_rwmutex sync.RWMutex
var pool_all map[string]*gpool.Pool

func init() {
	pool_all = make(map[string]*gpool.Pool)
}

func Find(device int, w, h int) *gpool.Pool {

	index := fmt.Sprintf("%dx%dx%d", device, w, h)
	var pool *gpool.Pool
	poll_rwmutex.RLock()
	found, ok := pool_all[index]
	poll_rwmutex.RUnlock()
	if !ok {
		pool = gpool.New(0, func() (interface{}, error) {
			image := NewImage(nil, w, h, device)
			// fmt.Printf("!!!!new device:%d\n", device)
			return image, nil
		})
		//写入数据
		poll_rwmutex.Lock()
		pool_all[index] = pool
		poll_rwmutex.Unlock()
	} else {
		pool = found
	}

	return pool

}
