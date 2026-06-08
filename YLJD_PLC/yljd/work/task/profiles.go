package task

import (
	"sync"
	"yljd/internal/devdrv"
	"yljd/models"
)

type TaskInfo struct {
	Live bool //是否在线

	// liveModbusId map[int]bool //低下的设备是否是离线的
	// liveModbusId map[string]bool //低下的设备是否是离线的
	liveModbusId map[string]models.LiveTable //低下的设备是否是离线的
	m            sync.RWMutex
	// Device *models.DeviceTable //信息表
	// Nodes  map[string]NodeInfo //分节点
	// DeviceInfo protocol.DeviceInfo
	// Nodes      map[string]protocol.NodeInfo //分节点

	Device models.DeviceTable //信息表

	// m sync.RWMutex //读写锁

	handler devdrv.DevDrv //操作的句柄
}

type TaskHandler struct {
	m sync.Map
}

var taskhandler TaskHandler
