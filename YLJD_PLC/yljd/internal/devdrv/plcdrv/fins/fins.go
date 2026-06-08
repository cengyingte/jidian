package fins

import (
	"errors"
	"sync"
	"time"
	"yljd/internal/devdrv/dstate"
	"yljd/pkg/logtool"
)

type Handler struct {
	ip       string
	dst_port int

	dst_node, dst_unit byte //目标的信息
	src_node, src_unit byte //自己的信息
	src_port           int

	// dsc_addr UDPAddress
	// src_addr UDPAddress

	// c *UdpClient

	dsc_addr TCPAddress
	src_addr TCPAddress

	c *TcpClient

	m sync.Mutex

	// cache_type  byte     //memoryArea
	cache_buf_hr   []uint16 // 缓存
	cache_index_hr int      // 起始位 0xffffffff的时候需要去重新读取
	cache_len_hr   int      // 大小  最大1024,最小32字节

	cache_buf_dm   []uint16 // 缓存
	cache_index_dm int      // 起始位 0xffffffff的时候需要去重新读取
	cache_len_dm   int      // 大小  最大1024,最小32字节

	cache_buf_wr   []uint16 // 缓存
	cache_index_wr int      // 起始位 0xffffffff的时候需要去重新读取
	cache_len_wr   int      // 大小  最大1024,最小32字节

	cache_buf_cio   []uint16 // 缓存
	cache_index_cio int      // 起始位 0xffffffff的时候需要去重新读取
	cache_len_cio   int      // 大小  最大1024,最小32字节

	cache_flag bool
}

var local_port int = dstate.PLC_OMRON_UDP_PORT_START

// NewHandler 新建对象
func NewHandler() *Handler {
	//分配一个端口
	local_port++
	return &Handler{
		src_port: local_port,
	}
}

func (h *Handler) Init(p interface{}) int {
	paras, ok := p.(dstate.PlcDrv)
	if ok {
		h.ip = paras.Ip
		h.dst_port = paras.Dst_port
		h.dst_node = paras.Dst_node
		h.dst_unit = paras.Dst_unit
		h.src_node = paras.Src_node
		h.src_unit = paras.Src_unit

		// h.src_addr = NewUdpAddress("", h.src_port, 0, paras.Src_node, paras.Src_unit)
		// h.dsc_addr = NewUdpAddress(h.ip, h.dst_port, 0, paras.Dst_node, paras.Dst_unit)
		h.src_addr = NewTcpAddress("", h.src_port, 0, paras.Src_node, paras.Src_unit)
		h.dsc_addr = NewTcpAddress(h.ip, h.dst_port, 0, paras.Dst_node, paras.Dst_unit)

	} else {
		return dstate.ERROR
	}
	return dstate.SUCCESS
}

func (h *Handler) SetCache(cache_len int) int {
	if cache_len < 32 {
		cache_len = 32
	}
	if cache_len > 1024 {
		cache_len = 1024
	}
	if !h.cache_flag {
		h.cache_len_dm = cache_len
		h.cache_buf_dm = make([]uint16, h.cache_len_dm)
		h.cache_index_dm = dstate.Default_Buff_INDEX

		h.cache_len_hr = cache_len
		h.cache_buf_hr = make([]uint16, h.cache_len_hr)
		h.cache_index_hr = dstate.Default_Buff_INDEX

		h.cache_len_wr = cache_len
		h.cache_buf_wr = make([]uint16, h.cache_len_wr)
		h.cache_index_wr = dstate.Default_Buff_INDEX

		h.cache_len_cio = cache_len
		h.cache_buf_cio = make([]uint16, h.cache_len_cio)
		h.cache_index_cio = dstate.Default_Buff_INDEX

		h.cache_flag = true
	}

	return dstate.SUCCESS
}

func (h *Handler) ReloadCache() int {
	h.m.Lock()
	defer h.m.Unlock()
	h.cache_index_dm = dstate.Default_Buff_INDEX
	h.cache_index_hr = dstate.Default_Buff_INDEX
	h.cache_index_wr = dstate.Default_Buff_INDEX
	h.cache_index_cio = dstate.Default_Buff_INDEX
	return dstate.SUCCESS
}

func (h *Handler) DeInit() int {
	return dstate.SUCCESS
}
func (h *Handler) Connect() int {
	if h.c == nil {
		// c, err := NewUdpClient(h.src_addr, h.dsc_addr)
		// if err != nil {
		// 	return dstate.ERROR
		// }
		// // fmt.Println("connect")
		c, err := NewTcpClient(h.src_addr, h.dsc_addr)
		if err != nil {
			// // fmt.Println("connect err : ", err)
			return dstate.ERROR
		}
		h.c = c
		logtool.Handler.Info("h.dsc_addr %s connect success", h.dsc_addr.TcpAddress.IP)
		//延迟下,防止下发失败
		time.Sleep(time.Second * 3)
	}
	return dstate.SUCCESS
}

func (h *Handler) DisConnect() int {
	if h.c != nil {
		h.c.Close()
		h.c = nil
	}
	return dstate.SUCCESS
}

func (h *Handler) GetState() int {
	return dstate.SUCCESS
}
func (h *Handler) Version() (string, string) {
	return "", ""
}

func (h *Handler) WriteWords(memoryArea string, address uint16, data []uint16, m_id string) error {
	h.m.Lock()
	defer h.m.Unlock()
	h.Connect()
	if h.c == nil {
		return errors.New("please init")
	}
	h.c.SetTimeoutMs(3000)
	memoryArea_b := byte(0)
	if memoryArea == "HR" {
		memoryArea_b = MemoryAreaHRWord
	} else if memoryArea == "DM" {
		memoryArea_b = MemoryAreaDMWord
	} else if memoryArea == "WR" {
		memoryArea_b = MemoryAreaWRWord
	} else if memoryArea == "CIO" {
		memoryArea_b = MemoryAreaCIOWord
	}
	err := h.c.WriteWords(memoryArea_b, address, data)
	if err != nil {
		// fmt.Println("WriteWords err : ", err)
		h.DisConnect()
	}
	return err
}
func (h *Handler) WriteBytes(memoryArea string, address uint16, data []byte, m_id string) error {
	h.m.Lock()
	defer h.m.Unlock()
	h.Connect()
	if h.c == nil {
		return errors.New("please init")
	}
	h.c.SetTimeoutMs(3000)
	memoryArea_b := byte(0)
	if memoryArea == "HR" {
		memoryArea_b = MemoryAreaHRWord
	} else if memoryArea == "DM" {
		memoryArea_b = MemoryAreaDMWord
	} else if memoryArea == "WR" {
		memoryArea_b = MemoryAreaWRWord
	} else if memoryArea == "CIO" {
		memoryArea_b = MemoryAreaCIOWord
	}
	err := h.c.WriteBytes(memoryArea_b, address, data)
	if err != nil {
		// fmt.Println("WriteBytes err : ", err)
		h.DisConnect()
	}
	return err
}

func (h *Handler) WriteBits(memoryArea string, address uint16, bitOffset byte, data []bool, m_id string) error {
	h.m.Lock()
	defer h.m.Unlock()
	h.Connect()
	if h.c == nil {
		return errors.New("please init")
	}
	h.c.SetTimeoutMs(3000)
	memoryArea_b := byte(0)
	if memoryArea == "HR" {
		memoryArea_b = MemoryAreaHRBit
	} else if memoryArea == "DM" {
		memoryArea_b = MemoryAreaDMBit
	} else if memoryArea == "WR" {
		memoryArea_b = MemoryAreaWRBit
	} else if memoryArea == "CIO" {
		memoryArea_b = MemoryAreaCIOBit
	}
	err := h.c.WriteBits(memoryArea_b, address, bitOffset, data)
	if err != nil {
		// fmt.Println("WriteBits err : ", err)
		h.DisConnect()
	}
	return err
}

func (h *Handler) readCache(memoryArea string, address uint16, readCount uint16, m_id string) error {
	h.Connect()
	if h.c == nil {
		return errors.New("please init")
	}
	memoryArea_b := byte(0)
	if memoryArea == "HR" {
		memoryArea_b = MemoryAreaHRWord
	} else if memoryArea == "DM" {
		memoryArea_b = MemoryAreaDMWord
	} else if memoryArea == "WR" {
		memoryArea_b = MemoryAreaWRWord
	} else if memoryArea == "CIO" {
		memoryArea_b = MemoryAreaCIOWord
	}

	if memoryArea_b == MemoryAreaHRBit || memoryArea_b == MemoryAreaHRWord {
		if h.cache_index_hr <= int(address) && h.cache_index_hr+h.cache_len_hr >= int(address+readCount) {
			return nil
		}
		h.c.SetTimeoutMs(3000)
		data, err := h.c.ReadWords(MemoryAreaHRWord, address, uint16(h.cache_len_hr))
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryAreaHRWord ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_hr, memoryArea)
			return errors.New("please reconnect")
		}
		h.cache_index_hr = int(address)
		h.cache_buf_hr = data
	} else if memoryArea_b == MemoryAreaDMBit || memoryArea_b == MemoryAreaDMWord {
		if h.cache_index_dm <= int(address) && h.cache_index_dm+h.cache_len_dm >= int(address+readCount) {
			return nil
		}
		h.c.SetTimeoutMs(3000)
		data, err := h.c.ReadWords(MemoryAreaDMWord, address, uint16(h.cache_len_dm))
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryAreaDMWord ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_hr, memoryArea)
			return errors.New("please reconnect")
		}
		h.cache_index_dm = int(address)
		h.cache_buf_dm = data
	} else if memoryArea_b == MemoryAreaWRBit || memoryArea_b == MemoryAreaWRWord {
		if h.cache_index_wr <= int(address) && h.cache_index_wr+h.cache_len_wr >= int(address+readCount) {
			return nil
		}
		h.c.SetTimeoutMs(3000)
		data, err := h.c.ReadWords(MemoryAreaWRWord, address, uint16(h.cache_len_wr))
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryAreaWRWord ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_wr, memoryArea)
			return errors.New("please reconnect")
		}
		h.cache_index_wr = int(address)
		h.cache_buf_wr = data
	} else if memoryArea_b == MemoryAreaCIOBit || memoryArea_b == MemoryAreaCIOWord {
		if h.cache_index_cio <= int(address) && h.cache_index_cio+h.cache_len_cio >= int(address+readCount) {
			return nil
		}
		h.c.SetTimeoutMs(3000)
		data, err := h.c.ReadWords(MemoryAreaCIOWord, address, uint16(h.cache_len_cio))
		if err != nil {
			h.DisConnect()
			logtool.Handler.Info("MemoryAreaCIOWord ip : %s dst_port : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
				h.ip, h.dst_port, err, m_id,
				address, h.cache_len_cio, memoryArea)
			return errors.New("please reconnect")
		}
		h.cache_index_cio = int(address)
		h.cache_buf_cio = data
	}

	return nil
}

func (h *Handler) ReadWords(memoryArea string, address uint16, readCount uint16, m_id string) ([]uint16, error) {
	h.m.Lock()
	defer h.m.Unlock()

	err := h.readCache(memoryArea, address, readCount, m_id)
	if err != nil {
		return []uint16{}, err
	}
	memoryArea_b := byte(0)
	if memoryArea == "HR" {
		memoryArea_b = MemoryAreaHRWord
	} else if memoryArea == "DM" {
		memoryArea_b = MemoryAreaDMWord
	} else if memoryArea == "WR" {
		memoryArea_b = MemoryAreaWRWord
	} else if memoryArea == "CIO" {
		memoryArea_b = MemoryAreaCIOWord
	}
	if memoryArea_b == MemoryAreaHRWord {
		//直接去缓存读取数据
		realstart := int(address) - int(h.cache_index_hr)
		return h.cache_buf_hr[realstart : realstart+int(readCount)], err
	} else if memoryArea_b == MemoryAreaDMWord {
		//直接去缓存读取数据
		realstart := int(address) - int(h.cache_index_dm)
		return h.cache_buf_dm[realstart : realstart+int(readCount)], err
	} else if memoryArea_b == MemoryAreaWRWord {
		//直接去缓存读取数据
		realstart := int(address) - int(h.cache_index_wr)
		return h.cache_buf_wr[realstart : realstart+int(readCount)], err
	} else if memoryArea_b == MemoryAreaCIOWord {
		//直接去缓存读取数据
		realstart := int(address) - int(h.cache_index_cio)
		return h.cache_buf_cio[realstart : realstart+int(readCount)], err
	}
	return []uint16{}, errors.New("memoryArea err")
}

func (h *Handler) ReadBytes(memoryArea string, address uint16, readCount uint16, m_id string) ([]byte, error) {
	//无效接口
	return []byte{}, nil
}

func (h *Handler) ReadBits(memoryArea string, address uint16, bitOffset byte, readCount uint16, m_id string) ([]bool, error) {
	h.m.Lock()
	defer h.m.Unlock()

	if int(bitOffset)+int(readCount) > 16 {
		return []bool{}, errors.New("please check input")
	}

	err := h.readCache(memoryArea, address, readCount, m_id)
	if err != nil {
		return []bool{}, err
	}
	memoryArea_b := byte(0)
	if memoryArea == "HR" {
		memoryArea_b = MemoryAreaHRBit
	} else if memoryArea == "DM" {
		memoryArea_b = MemoryAreaDMBit
	} else if memoryArea == "WR" {
		memoryArea_b = MemoryAreaWRBit
	} else if memoryArea == "CIO" {
		memoryArea_b = MemoryAreaCIOBit
	}
	var data uint16
	if memoryArea_b == MemoryAreaHRBit {
		data = h.cache_buf_hr[int(address)-int(h.cache_index_hr)]
	} else if memoryArea_b == MemoryAreaDMBit {
		data = h.cache_buf_dm[int(address)-int(h.cache_index_dm)]
	} else if memoryArea_b == MemoryAreaWRBit {
		data = h.cache_buf_wr[int(address)-int(h.cache_index_wr)]
	} else if memoryArea_b == MemoryAreaCIOBit {
		data = h.cache_buf_cio[int(address)-int(h.cache_index_cio)]
	}

	rdata := make([]bool, readCount)
	for i := int(bitOffset); i < (int(readCount) + int(bitOffset)); i++ {
		rdata[i-int(bitOffset)] = (bool)((int(data) >> i & 0x01) != 0)
	}
	return rdata, err
}
