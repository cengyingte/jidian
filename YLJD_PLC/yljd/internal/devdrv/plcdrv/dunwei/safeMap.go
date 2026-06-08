package dunwei

import (
	"sync"
	"time"
	"yljd/pkg/logtool"
)

type item struct {
	value    byte
	UpLoadAt time.Time
}

type SafeMap struct {
	// data    map[string]item
	data    map[string]*item
	mu      sync.Mutex
	timeout time.Duration
}

// 将处理结果存入SafeMap中
// func (sm *SafeMap) Set(key []byte, value byte) {
func (sm *SafeMap) Set(serialNumber string, value byte) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	itemcontrol, nofirst := sm.data[serialNumber]
	if !nofirst {
		logtool.Handler.Info("first SafeMap.Set %v %v", serialNumber, value)
	}
	if itemcontrol == nil {
		itemcontrol = &item{}
		sm.data[serialNumber] = itemcontrol
	}
	itemcontrol.value = value
	itemcontrol.UpLoadAt = time.Now()

	// boolValue := (value == 1)
	// sm.data[serialNumber] = item{
	// 	value: value,
	// 	// UpLoadAt: time.Now().Add(sm.timeout),
	// 	// 从超时时间改为上报时间
	// 	UpLoadAt: time.Now(),
	// }
	//logtool.Handler.Info("SafeMap.Set %v %v", serialNumber, value)
}

// 根据序列号m_id获取bool值
func (sm *SafeMap) Get(m_id string) byte {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	item, exists := sm.data[m_id]
	//logtool.Handler.Info("SafeMap.Get %v %v", m_id, item)
	if !exists {
		//logtool.Handler.Info("m_id %v is not exists", m_id)
		return 2
	}
	if time.Since(item.UpLoadAt) > sm.timeout {
		//logtool.Handler.Info("m_id %v is offline", m_id)
		return 2
	}
	// logtool.Handler.Info("SafeMap.Get %v", value)
	return item.value
}
