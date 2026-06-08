package ignoremodbus

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"
	"yljd/internal/devdrv/dstate"
	"yljd/pkg/logtool"
)

type Handler struct {
	ip       string
	dst_port int

	c   *ModbusClient
	run int //0:第一次连接 1:连接成功 2:连接失败请重连
	m   sync.Mutex
	l   time.Time //记录上一次连接的时间
	// m_id        uint8
	memoryArea  string //缓存结果的	memoryArea  用来存 02 03 04指令的区分,不指定默认03指令
	m_id        string
	cache_buf   []uint16 // 缓存
	cache_index int      // 起始位 0xffffffff的时候需要去重新读取
	cache_len   int      // 大小  最大1024,最小32字节
	cache_flag  bool
}

// NewHandler 新建对象
func NewHandler() *Handler {
	return &Handler{
		l: time.Now().Add(-5 * time.Second),
	}
}

func (h *Handler) autoconnect() int {
	if h.run == 1 {
		return dstate.SUCCESS
	}
	if h.l.Add(time.Second * 3).After(time.Now()) {
		//需要等3s后在进行下一次连接
		return dstate.ERROR
	}
	if h.c != nil {
		if h.run == 0 {
			err := h.c.Open()
			if err == nil {
				h.run = 1
				h.l = time.Now()
				return dstate.SUCCESS
			}
		} else {
			h.c.Close()
			err := h.c.Open()
			if err == nil {
				h.run = 1
				h.l = time.Now()
				// time.Sleep(time.Second)
				return dstate.SUCCESS
			}
		}
	}
	return dstate.ERROR
}

func (h *Handler) Init(p interface{}) int {
	paras, ok := p.(dstate.ModbusDrv)
	if ok {
		h.ip = paras.Ip
		h.dst_port = paras.Dst_port
		h.run = 0
	} else {
		return dstate.ERROR
	}
	return dstate.SUCCESS
}
func (h *Handler) SetCache(cache_len int) int {
	if cache_len < 16 {
		cache_len = 16
	}
	if cache_len > 122 {
		cache_len = 122
	}
	if !h.cache_flag {
		h.cache_len = cache_len
		h.cache_buf = make([]uint16, h.cache_len)
		h.cache_index = dstate.Default_Buff_INDEX
		h.cache_flag = true
	}

	return dstate.SUCCESS
}

func (h *Handler) ReloadCache() int {
	h.m.Lock()
	defer h.m.Unlock()
	h.cache_index = dstate.Default_Buff_INDEX
	return dstate.SUCCESS
}

func (h *Handler) DeInit() int {
	return dstate.SUCCESS
}
func (h *Handler) Connect() int {
	if h.c == nil {
		c, err := NewClient(
			&ClientConfiguration{
				URL:     fmt.Sprintf("tcp://%s:%d", h.ip, h.dst_port),
				Timeout: time.Second * 5,
			},
		)
		if err != nil {
			return dstate.ERROR
		}
		h.c = c
	}
	return dstate.SUCCESS
}

func (h *Handler) DisConnect() int {
	if h.c != nil {
		h.c.Close()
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
	if h.c == nil {
		return errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()
	if h.autoconnect() != dstate.SUCCESS {
		return errors.New("please connect")
	}
	if m_id != "" {
		m_id_b, _ := strconv.Atoi(m_id)
		h.c.SetUnitId(uint8(m_id_b))
	} else {
		//给个默认值
		h.c.SetUnitId(1)
	}
	err := h.c.WriteRegisters(address, data)
	if err != nil {
		h.run = 2
	}
	// err := h.c.WriteWords(memoryArea, address, data)
	return err
}
func (h *Handler) WriteBytes(memoryArea string, address uint16, data []byte, m_id string) error {
	if h.c == nil {
		return errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()
	if h.autoconnect() != dstate.SUCCESS {
		return errors.New("please connect")
	}
	// err := h.c.WriteBytes(memoryArea, address, data)
	if m_id != "" {
		m_id_b, _ := strconv.Atoi(m_id)
		h.c.SetUnitId(uint8(m_id_b))
	} else {
		//给个默认值
		h.c.SetUnitId(1)
	}
	err := h.c.WriteBytes(address, data)
	if err != nil {
		h.run = 2
	}
	return err
}

func (h *Handler) WriteBits(memoryArea string, address uint16, bitOffset byte, data []bool, m_id string) error {
	if h.c == nil {
		return errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()
	if h.autoconnect() != dstate.SUCCESS {
		return errors.New("please connect")
	}
	// err := h.c.WriteBits(memoryArea, address, bitOffset, data)
	if m_id != "" {
		m_id_b, _ := strconv.Atoi(m_id)
		h.c.SetUnitId(uint8(m_id_b))
	} else {
		//给个默认值
		h.c.SetUnitId(1)
	}
	var err error
	if len(data) == 1 {
		err = h.c.WriteCoil(address, data[0])
	} else {
		err = h.c.WriteCoils(address, data)
	}
	if err != nil {
		h.run = 2
	}
	return err
	// return nil
}

func (h *Handler) readCache(memoryArea string, address uint16, readCount uint16, m_id string) error {
	if h.c == nil {
		return errors.New("please init")
	}
	if h.autoconnect() != dstate.SUCCESS {
		return errors.New("please connect")
	}
	if h.memoryArea == memoryArea && h.m_id == m_id && h.cache_index <= int(address) && h.cache_index+h.cache_len >= int(address+readCount) {
		return nil
	}
	if m_id != "" {
		m_id_b, _ := strconv.Atoi(m_id)
		h.c.SetUnitId(uint8(m_id_b))
	} else {
		//给个默认值
		h.c.SetUnitId(1)
	}
	memoryArea_b, _ := strconv.Atoi(memoryArea)
	var data []uint16
	var err error
	if memoryArea_b == 4 {
		// code 04
		data, err = h.c.ReadRegisters(address, uint16(h.cache_len), 1)
		if err != nil {
			logtool.Handler.Info("ip : %s port : %d ,lost err : %+v, address : %d h.cache_len : %d",
				h.ip, h.dst_port, err,
				address, h.cache_len)
			h.run = 2
			return err
		}
	} else if memoryArea_b == 2 {
		// code 02
		if h.cache_len == 1 {
			temp_data, err := h.c.ReadDiscreteInput(address)
			if err != nil {
				logtool.Handler.Info("ip : %s port : %d ,lost err : %+v, address : %d h.cache_len : %d",
					h.ip, h.dst_port, err,
					address, h.cache_len)
				h.run = 2
				return err
			}
			//转换赋值
			if temp_data {
				data = append(data, 1)
			} else {
				data = append(data, 0)
			}
		} else {
			temp_datas, err := h.c.ReadDiscreteInputs(address, uint16(h.cache_len))
			if err != nil {
				logtool.Handler.Info("ip : %s port : %d ,lost err : %+v, address : %d h.cache_len : %d",
					h.ip, h.dst_port, err,
					address, h.cache_len)
				h.run = 2
				return err
			}
			//转换赋值
			for i := 0; i < h.cache_len; i++ {
				if temp_datas[i] {
					data = append(data, 1)
				} else {
					data = append(data, 0)
				}
			}
		}
	} else if memoryArea_b == 1 {
		// code 01
		if h.cache_len == 1 {
			temp_data, err := h.c.ReadCoil(address)
			if err != nil {
				logtool.Handler.Info("ip : %s port : %d ,lost err : %+v, address : %d h.cache_len : %d",
					h.ip, h.dst_port, err,
					address, h.cache_len)
				h.run = 2
				return err
			}
			//转换赋值
			if temp_data {
				data = append(data, 1)
			} else {
				data = append(data, 0)
			}
		} else {
			temp_datas, err := h.c.ReadCoils(address, uint16(h.cache_len))
			if err != nil {
				logtool.Handler.Info("ip : %s port : %d ,lost err : %+v, address : %d h.cache_len : %d",
					h.ip, h.dst_port, err,
					address, h.cache_len)
				h.run = 2
				return err
			}
			//转换赋值
			for i := 0; i < h.cache_len; i++ {
				if temp_datas[i] {
					data = append(data, 1)
				} else {
					data = append(data, 0)
				}
			}
			// fmt.Printf("ip : %s port : %d , address : %d h.cache_len : %d data : %v\n",
			// 	h.ip, h.dst_port, address, h.cache_len, data)
		}
	} else {
		// 默认采用 code 03
		data, err = h.c.ReadRegisters(address, uint16(h.cache_len), 0)
		if err != nil {
			logtool.Handler.Info("ip : %s port : %d ,lost err : %+v, address : %d h.cache_len : %d",
				h.ip, h.dst_port, err,
				address, h.cache_len)
			h.run = 2
			return err
		}
	}
	h.cache_index = int(address)
	h.cache_buf = data
	h.m_id = m_id
	h.memoryArea = memoryArea
	// time.Sleep(time.Millisecond * 100)
	if h.cache_len > 100 {
		// time.Sleep(time.Millisecond * 300)
		time.Sleep(time.Millisecond * 1000)
	}
	return err
}

func (h *Handler) ReadWords(memoryArea string, address uint16, readCount uint16, m_id string) ([]uint16, error) {
	h.m.Lock()
	defer h.m.Unlock()

	err := h.readCache(memoryArea, address, readCount, m_id)
	if err != nil {
		return []uint16{}, err
	}
	//直接去缓存读取数据
	realstart := int(address) - int(h.cache_index)
	return h.cache_buf[realstart : realstart+int(readCount)], err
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

	data := h.cache_buf[int(address)-int(h.cache_index)]

	rdata := make([]bool, readCount)
	for i := int(bitOffset); i < (int(readCount) + int(bitOffset)); i++ {
		if memoryArea == "1" {
			rdata[i-int(bitOffset)] = (bool)((int(h.cache_buf[int(address)-int(h.cache_index)+i-int(bitOffset)]) & 0x01) != 0)
		} else {
			rdata[i-int(bitOffset)] = (bool)((int(data) >> i & 0x01) != 0)
		}
	}
	// if address == 3001 {
	// 	fmt.Printf("bitOffset %v, readCount %v,h.cache_buf %v,rdata %v,address %v,cache_index %v\n", bitOffset, readCount, h.cache_buf, rdata, address, h.cache_index)
	// }
	return rdata, err
}
