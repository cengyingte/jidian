package usiemens

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	"yljd/internal/devdrv/dstate"
	"yljd/pkg/logtool"
	// "github.com/robinson/gos7"
)

type Handler struct {
	ip       string
	dst_port int

	localTSAP uint16

	rack int //机架号
	slot int //槽位号

	h *TCPClientHandler

	c Client

	m sync.Mutex
	l time.Time //记录上一次连接的时间

	cache_buf_m   []uint8 // 缓存
	cache_index_m int     // 起始位 0xffffffff的时候需要去重新读取
	cache_len_m   int     // 大小  最大1024,最小32字节

	cache_buf_i   []uint8 // 缓存
	cache_index_i int     // 起始位 0xffffffff的时候需要去重新读取
	cache_len_i   int     // 大小  最大1024,最小32字节

	cache_buf_o   []uint8 // 缓存
	cache_index_o int     // 起始位 0xffffffff的时候需要去重新读取
	cache_len_o   int     // 大小  最大1024,最小32字节

	cache_buf_db   []uint8 // 缓存
	cache_index_db int     // 起始位 0xffffffff的时候需要去重新读取
	cache_len_db   int     // 大小  最大1024,最小32字节
	cache_num_db   int     //db属于哪个块

	cache_flag bool
}

// NewHandler 新建对象
func NewHandler() *Handler {
	return &Handler{
		l: time.Now().Add(-5 * time.Second),
	}
}

func (h *Handler) Init(p interface{}) int {
	paras, ok := p.(dstate.SiemensDrv)
	if ok {
		h.ip = paras.Ip
		h.dst_port = paras.Dst_port
		h.rack = paras.Rack
		h.slot = paras.Slot
		h.localTSAP = uint16(paras.LocalTSAP)
		// h.h.Timeout = paras.Timeout
		// h.h.IdleTimeout = paras.IdleTimeout
		// h.h.Logger = log.New(os.Stdout, "usiemens:", log.LstdFlags)
	} else {
		return dstate.ERROR
	}
	return dstate.SUCCESS
}

func (h *Handler) SetCache(cache_len int) int {
	if cache_len < 4 {
		cache_len = 4
	}
	if cache_len > 1024 {
		cache_len = 1024
	}
	if !h.cache_flag {

		// h.cache_len_m = 4 //限定4
		h.cache_len_m = 1 //限定1
		h.cache_buf_m = make([]uint8, h.cache_len_m)
		h.cache_index_m = dstate.Default_Buff_INDEX

		// h.cache_len_i = 4 //限定4
		h.cache_len_i = 1 //限定1
		h.cache_buf_i = make([]uint8, h.cache_len_i)
		h.cache_index_i = dstate.Default_Buff_INDEX

		// h.cache_len_o = 4 //限定4
		h.cache_len_o = 1 //限定1
		h.cache_buf_o = make([]uint8, h.cache_len_o)
		h.cache_index_o = dstate.Default_Buff_INDEX

		h.cache_len_db = cache_len
		h.cache_buf_db = make([]uint8, h.cache_len_db)
		h.cache_index_db = dstate.Default_Buff_INDEX
	}

	return dstate.SUCCESS
}

func (h *Handler) ReloadCache() int {
	h.m.Lock()
	defer h.m.Unlock()
	h.cache_index_m = dstate.Default_Buff_INDEX
	h.cache_index_i = dstate.Default_Buff_INDEX
	h.cache_index_o = dstate.Default_Buff_INDEX
	h.cache_index_db = dstate.Default_Buff_INDEX
	return dstate.SUCCESS
}

func (h *Handler) DeInit() int {
	h.DisConnect()
	return dstate.SUCCESS
}

// 建立客户端
func (h *Handler) Connect() int {
	if h.h == nil {
		url := fmt.Sprintf("%s:%d", h.ip, h.dst_port)
		// h.h = gos7.NewTCPClientHandler(url, h.rack, h.slot)
		// h.h = gos7.NewTCPClientHandlerWithConnectType(url, h.rack, h.slot, 3)
		h.h = NewTCPClientHandlerWithConnectTypeWithLocalTSAP(url, h.rack, h.slot, 3, h.localTSAP)
		if h.h == nil {
			//fmt.Printf("h.h is nil\n")
			return dstate.ERROR
		}
		h.h.Timeout = time.Second * 3
		h.h.IdleTimeout = time.Second * 360
		// h.h.Logger = log.New(os.Stdout, "usiemens:", log.LstdFlags)
		err := h.h.Connect()
		if err != nil {
			h.h = nil
			fmt.Printf("h.h is Connect err %v\n", err)
			return dstate.ERROR
		}
		h.c = NewClient(h.h)
		if h.c == nil {
			h.h = nil
			h.c = nil
			//fmt.Printf("h.c is nil\n")
			return dstate.ERROR
		}
	}
	return dstate.SUCCESS
}

// 断连
func (h *Handler) DisConnect() int {
	if h.c != nil {
		h.c = nil
	}
	if h.h != nil {
		h.h.Close()
		h.h = nil
	}

	return dstate.SUCCESS
}

func (h *Handler) GetState() int {
	// if h.c!=nil {
	// 	h.c.PLCGetStatus()
	// }
	return dstate.SUCCESS
}

func (h *Handler) Version() (string, string) {
	return "", ""
}

func getDbNum(memoryArea string) int {
	var dbNumber int

	arr := strings.Split(memoryArea, "_")
	if len(arr) == 2 {
		dbNumber, _ = strconv.Atoi(arr[1])
	}
	if dbNumber <= 0 {
		dbNumber = 1
	}
	return dbNumber
}

func (h *Handler) readCache(memoryArea string, address uint16, readCount uint16, m_id string) error {
	h.Connect()
	if h.c == nil {
		return errors.New("please init")
	}

	if memoryArea == "m" {
		if h.cache_index_m <= int(address) && h.cache_index_m+h.cache_len_m >= int(address+readCount) {
			return nil
		}
		err := h.c.AGReadMB(int(address), int(h.cache_len_m), h.cache_buf_m)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea m ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_m, memoryArea)
			return errors.New("please reconnect")
		}
		h.cache_index_m = int(address)
		return nil
	} else if memoryArea == "i" {
		if h.cache_index_i <= int(address) && h.cache_index_i+h.cache_len_i >= int(address+readCount) {
			return nil
		}
		err := h.c.AGReadEB(int(address), int(h.cache_len_i), h.cache_buf_i)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea i ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_i, memoryArea)
			return errors.New("please reconnect")
		}
		h.cache_index_i = int(address)
		return nil
	} else if memoryArea == "o" {
		if h.cache_index_o <= int(address) && h.cache_index_o+h.cache_len_o >= int(address+readCount) {
			return nil
		}
		err := h.c.AGReadAB(int(address), int(h.cache_len_o), h.cache_buf_o)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea o ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_o, memoryArea)
			return errors.New("please reconnect")
		}
		h.cache_index_o = int(address)

		return nil
	} else if memoryArea == "db" {
		if h.cache_index_db <= int(address) && h.cache_index_db+h.cache_len_db >= int(address+readCount) {
			return nil
		}
		err := h.c.AGReadDB(1, int(address), int(h.cache_len_db), h.cache_buf_db)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_db, memoryArea)
			return errors.New("please reconnect")
		}
		h.cache_index_db = int(address)
		if h.cache_len_db > 100 {
			time.Sleep(time.Millisecond * 500)
		}
		return nil
	} else if strings.HasPrefix(memoryArea, "db_") {
		dbNumber := getDbNum(memoryArea)
		if h.cache_num_db == dbNumber && h.cache_index_db <= int(address) && h.cache_index_db+h.cache_len_db >= int(address+readCount) {
			return nil
		}
		err := h.c.AGReadDB(dbNumber, int(address), int(h.cache_len_db), h.cache_buf_db)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_db, memoryArea)
			return errors.New("please reconnect")
		}
		h.cache_num_db = dbNumber
		h.cache_index_db = int(address)
		if h.cache_len_db > 100 {
			time.Sleep(time.Millisecond * 500)
		}
		return nil
	}
	logtool.Handler.Info("MemoryArea notfound ip : %s dst_port : %d , m_id %s,address : %d  memoryArea : %s",
		h.ip, h.dst_port, m_id,
		address, memoryArea)

	return fmt.Errorf("please check memoryArea not found %s", memoryArea)
}

func (h *Handler) WriteWords(memoryArea string, address uint16, data []uint16, m_id string) error {
	h.m.Lock()
	defer h.m.Unlock()
	h.Connect()
	if h.c == nil {
		return errors.New("please init")
	}
	writebuf := []uint8{}
	for i := 0; i < len(data); i++ {
		writebuf = append(writebuf, []byte{byte(data[i] >> 8), byte(data[i])}...)
	}
	if memoryArea == "m" {
		err := h.c.AGWriteMB(int(address), len(writebuf), writebuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea m ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_m, memoryArea)
			return errors.New("please reconnect")
		}
	} else if memoryArea == "i" {
		err := h.c.AGWriteEB(int(address), len(writebuf), writebuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea i ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_i, memoryArea)
			return errors.New("please reconnect")
		}
	} else if memoryArea == "o" {
		err := h.c.AGWriteAB(int(address), len(writebuf), writebuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea o ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_o, memoryArea)
			return errors.New("please reconnect")
		}
	} else if memoryArea == "db" {
		err := h.c.AGWriteDB(1, int(address), len(writebuf), writebuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_db, memoryArea)
			return errors.New("please reconnect")
		}
	} else if strings.HasPrefix(memoryArea, "db_") {
		err := h.c.AGWriteDB(getDbNum(memoryArea), int(address), len(writebuf), writebuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_db, memoryArea)
			return errors.New("please reconnect")
		}
	}
	return nil
}

func (h *Handler) WriteBytes(memoryArea string, address uint16, data []byte, m_id string) error {
	h.m.Lock()
	defer h.m.Unlock()
	h.Connect()
	if h.c == nil {
		return errors.New("please init")
	}

	if memoryArea == "m" {
		err := h.c.AGWriteMB(int(address), len(data), data)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea m ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_m, memoryArea)
			return errors.New("please reconnect")
		}
	} else if memoryArea == "i" {
		err := h.c.AGWriteEB(int(address), len(data), data)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_db, memoryArea)
			return errors.New("please reconnect")
		}
	} else if memoryArea == "o" {
		err := h.c.AGWriteAB(int(address), len(data), data)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_db, memoryArea)
			return errors.New("please reconnect")
		}
	} else if memoryArea == "db" {
		err := h.c.AGWriteDB(1, int(address), len(data), data)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_db, memoryArea)
			return errors.New("please reconnect")
		}
	} else if strings.HasPrefix(memoryArea, "db_") {
		err := h.c.AGWriteDB(getDbNum(memoryArea), int(address), len(data), data)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_db, memoryArea)
			return errors.New("please reconnect")
		}
	}
	return nil
}

func setBoolAt(b byte, bitPos uint, data bool) byte {
	if data {
		return b | (1 << bitPos)
	}
	return b &^ (1 << bitPos)
}

func (h *Handler) WriteBits(memoryArea string, address uint16, bitOffset byte, data []bool, m_id string) error {

	h.m.Lock()
	defer h.m.Unlock()

	writelen := int(bitOffset) + (len(data))
	if writelen > 8 {
		return errors.New("please check input")
	}

	h.Connect()
	if h.c == nil {
		return errors.New("please init")
	}
	readbuf := make([]byte, 1)
	if memoryArea == "m" {
		err := h.c.AGReadMB(int(address), 1, readbuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea m read ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, 1, memoryArea)
			return errors.New("please reconnect")
		}
		tempbuf := byte(readbuf[0])
		for i := int(bitOffset); i < writelen; i++ {
			tempbuf = setBoolAt(tempbuf, uint(i), data[i-int(bitOffset)])
		}
		if tempbuf != readbuf[0] {
			err := h.c.AGWriteMB(int(address), 1, []byte{tempbuf})
			if err != nil {
				h.DisConnect()
				logtool.Handler.Info("MemoryArea m wirete ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
					h.ip, h.dst_port, err, m_id,
					address, 1, memoryArea)
				return errors.New("please reconnect")
			}
		}
	} else if memoryArea == "i" {
		err := h.c.AGReadEB(int(address), 1, readbuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea i read ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, 1, memoryArea)
			return errors.New("please reconnect")
		}
		tempbuf := byte(readbuf[0])
		for i := int(bitOffset); i < writelen; i++ {
			tempbuf = setBoolAt(tempbuf, uint(i), data[i-int(bitOffset)])
		}
		if tempbuf != readbuf[0] {
			err := h.c.AGWriteEB(int(address), 1, []byte{tempbuf})
			if err != nil {
				h.DisConnect()
				logtool.Handler.Info("MemoryArea i wirete ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
					h.ip, h.dst_port, err, m_id,
					address, 1, memoryArea)
				return errors.New("please reconnect")
			}
		}
	} else if memoryArea == "o" {
		err := h.c.AGReadAB(int(address), 1, readbuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea o read ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, 1, memoryArea)
			return errors.New("please reconnect")
		}
		tempbuf := byte(readbuf[0])
		for i := int(bitOffset); i < writelen; i++ {
			tempbuf = setBoolAt(tempbuf, uint(i), data[i-int(bitOffset)])
		}
		if tempbuf != readbuf[0] {
			err := h.c.AGWriteAB(int(address), 1, []byte{tempbuf})
			if err != nil {
				h.DisConnect()
				logtool.Handler.Info("MemoryArea o wirete ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
					h.ip, h.dst_port, err, m_id,
					address, 1, memoryArea)
				return errors.New("please reconnect")
			}
		}
	} else if memoryArea == "db" {
		err := h.c.AGReadDB(1, int(address), 1, readbuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db read ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, 1, memoryArea)
			return errors.New("please reconnect")
		}
		tempbuf := byte(readbuf[0])
		for i := int(bitOffset); i < writelen; i++ {
			tempbuf = setBoolAt(tempbuf, uint(i), data[i-int(bitOffset)])
		}
		if tempbuf != readbuf[0] {
			err := h.c.AGWriteDB(1, int(address), 1, []byte{tempbuf})
			if err != nil {
				h.DisConnect()
				logtool.Handler.Info("MemoryArea db wirete ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
					h.ip, h.dst_port, err, m_id,
					address, 1, memoryArea)
				return errors.New("please reconnect")
			}
		}
	} else if strings.HasPrefix(memoryArea, "db_") {
		dbNumber := getDbNum(memoryArea)
		err := h.c.AGReadDB(dbNumber, int(address), 1, readbuf)
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryArea db read ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, 1, memoryArea)
			return errors.New("please reconnect")
		}
		tempbuf := byte(readbuf[0])
		for i := int(bitOffset); i < writelen; i++ {
			tempbuf = setBoolAt(tempbuf, uint(i), data[i-int(bitOffset)])
		}
		if tempbuf != readbuf[0] {
			err := h.c.AGWriteDB(dbNumber, int(address), 1, []byte{tempbuf})
			if err != nil {
				h.DisConnect()
				logtool.Handler.Info("MemoryArea db wirete ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
					h.ip, h.dst_port, err, m_id,
					address, 1, memoryArea)
				return errors.New("please reconnect")
			}
		}
	}

	return nil
}

// memory 数据类型 address 点位 readCount 读取长度 m_id 第几位数据
func (h *Handler) ReadWords(memoryArea string, address uint16, readCount uint16, m_id string) ([]uint16, error) {
	h.m.Lock()
	defer h.m.Unlock()

	if memoryArea != "db" {
		return []uint16{}, fmt.Errorf("memoryArea  %s err != db", memoryArea)
	}

	err := h.readCache(memoryArea, address, readCount*2, m_id)
	if err != nil {
		return []uint16{}, err
	}
	realbuf := []uint16{}
	// if memoryArea == "m" {
	// 	realstart := int(address) - int(h.cache_index_m)
	// 	realcount := readCount * 2
	// 	for i := int(realstart); i < realstart+int(realcount); i = i + 2 {
	// 		realbuf = append(realbuf, uint16(uint16(h.cache_buf_m[i])<<8)+uint16(h.cache_buf_m[i+1]))
	// 	}
	// } else if memoryArea == "i" {
	// 	realstart := int(address) - int(h.cache_index_i)
	// 	realcount := readCount * 2
	// 	for i := int(realstart); i < realstart+int(realcount); i = i + 2 {
	// 		realbuf = append(realbuf, uint16(uint16(h.cache_buf_i[i])<<8)+uint16(h.cache_buf_i[i+1]))
	// 	}
	// } else if memoryArea == "o" {
	// 	realstart := int(address) - int(h.cache_index_o)
	// 	realcount := readCount * 2
	// 	for i := int(realstart); i < realstart+int(realcount); i = i + 2 {
	// 		realbuf = append(realbuf, uint16(uint16(h.cache_buf_o[i])<<8)+uint16(h.cache_buf_o[i+1]))
	// 	}
	// } else if memoryArea == "db" {
	// 	realstart := int(address) - int(h.cache_index_db)
	// 	realcount := readCount * 2
	// 	for i := int(realstart); i < realstart+int(realcount); i = i + 2 {
	// 		realbuf = append(realbuf, uint16(uint16(h.cache_buf_db[i])<<8)+uint16(h.cache_buf_db[i+1]))
	// 	}
	// }
	if memoryArea == "db" || strings.HasPrefix(memoryArea, "db_") {
		realstart := int(address) - int(h.cache_index_db)
		realcount := readCount * 2
		for i := int(realstart); i < realstart+int(realcount); i = i + 2 {
			realbuf = append(realbuf, uint16(uint16(h.cache_buf_db[i])<<8)+uint16(h.cache_buf_db[i+1]))
		}
	}
	return realbuf, nil
}

func (h *Handler) ReadBytes(memoryArea string, address uint16, readCount uint16, m_id string) ([]byte, error) {
	h.m.Lock()
	defer h.m.Unlock()

	err := h.readCache(memoryArea, address, readCount, m_id)
	if err != nil {
		return []byte{}, err
	}
	var datas []byte = make([]byte, readCount)
	if memoryArea == "m" {
		copy(datas, h.cache_buf_m[int(address)-int(h.cache_index_m):int(address+readCount)-int(h.cache_index_m)])
	} else if memoryArea == "i" {
		copy(datas, h.cache_buf_i[int(address)-int(h.cache_index_i):int(address+readCount)-int(h.cache_index_i)])
	} else if memoryArea == "o" {
		copy(datas, h.cache_buf_o[int(address)-int(h.cache_index_o):int(address+readCount)-int(h.cache_index_o)])
	} else if memoryArea == "db" || strings.HasPrefix(memoryArea, "db_") {
		copy(datas, h.cache_buf_db[int(address)-int(h.cache_index_db):int(address+readCount)-int(h.cache_index_db)])
	}
	return datas, err
}

// 从 bitOffset 开始，迭代到 readCount + bitOffset
func (h *Handler) ReadBits(memoryArea string, address uint16, bitOffset byte, readCount uint16, m_id string) ([]bool, error) {
	h.m.Lock()
	defer h.m.Unlock()
	if int(bitOffset)+int(readCount) > 8 {
		return []bool{}, errors.New("please check input")
	}

	err := h.readCache(memoryArea, address, readCount, m_id)
	if err != nil {
		return []bool{}, err
	}
	var data uint8
	if memoryArea == "m" {
		data = h.cache_buf_m[int(address)-int(h.cache_index_m)]
	} else if memoryArea == "i" {
		data = h.cache_buf_i[int(address)-int(h.cache_index_i)]
	} else if memoryArea == "o" {
		data = h.cache_buf_o[int(address)-int(h.cache_index_o)]
	} else if memoryArea == "db" || strings.HasPrefix(memoryArea, "db_") {
		data = h.cache_buf_db[int(address)-int(h.cache_index_db)]
	}
	rdata := make([]bool, readCount)
	for i := int(bitOffset); i < (int(readCount) + int(bitOffset)); i++ {
		rdata[i-int(bitOffset)] = (bool)((int(data) >> i & 0x01) != 0)
	}
	return rdata, err
}
