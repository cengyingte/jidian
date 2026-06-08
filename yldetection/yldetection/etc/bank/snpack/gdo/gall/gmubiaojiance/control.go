package gmubiaojiance

import "sync"

// 最大一个并发,用来控制每个模型最多初始化几次
var max_control = 2

//最多几个GPU实例
var max_gpu = 1

type controls_t struct {
	m     sync.Mutex
	index int
	c     map[int]*control
}

var controls controls_t

//设置每个算法在GPU的最大并发,跟踪和非跟踪会分开
func SetMaxControl(max int) {
	if max <= 0 {
		max = 1
	}
	max_control = max
}

//设置最多有多少个GPU
func SetMaxGPU(max int) {
	if max <= 0 {
		max = 1
	}
	max_gpu = max
}
