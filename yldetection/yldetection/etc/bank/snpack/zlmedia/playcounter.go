package zlmedia

import "sync"

var play_counter int = 0
var play_m sync.RWMutex
var play_handler map[int]*PlayerHandler = make(map[int]*PlayerHandler)

func (p *PlayerHandler) add_play_counter() {
	if p.index != 0 {
		return
	}
	play_m.Lock()
	play_counter++
	play_handler[play_counter] = p
	p.index = play_counter
	play_m.Unlock()
}

func (p *PlayerHandler) del_play_counter() {
	if p.index == 0 {
		return
	}
	play_m.Lock()
	delete(play_handler, p.index)
	p.index = 0
	play_m.Unlock()
}

func get_play(index int) *PlayerHandler {
	if index == 0 {
		return nil
	}
	var p *PlayerHandler
	var ok bool
	play_m.RLock()
	p, ok = play_handler[index]
	play_m.RUnlock()
	if !ok {
		return nil
	}
	return p
}
