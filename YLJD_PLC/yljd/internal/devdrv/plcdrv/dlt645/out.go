package dlt645

import (
	"errors"
	"log"
	"os"
	"runtime"
	"sync"
	"time"
	"yljd/internal/devdrv/dstate"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"

	"github.com/tarm/serial"
)

type Handler struct {
	c Client
	DLT645ClientHandler

	run int
	m   sync.Mutex
	l   time.Time
	// cache_buf   []uint16 // 缓存
	cache_buf   []uint8 // 缓存
	cache_index int     // 起始位 0xffffffff的时候需要去重新读取
	cache_len   int     // 大小  最大1024,最小32字节
	cache_flag  bool
	m_id        string // 设备号
	memory_area string // 读取的类型
	timeOut     time.Duration
}

// NewHandler 新建对象
func NewHandler() *Handler {
	return &Handler{
		l: time.Now().Add(-5 * time.Second),
	}
}

// 初始化
func (h *Handler) Init(p interface{}) int {
	paras, ok := p.(dstate.ModbusDrv)
	if ok {
		h.DLT645ClientHandler.Name = paras.Com
		h.DLT645ClientHandler.Baud = int(paras.Speed)
		h.DLT645ClientHandler.ReadTimeout = paras.TimeOut
		h.DLT645ClientHandler.StopBits = 1
		h.DLT645ClientHandler.Parity = serial.ParityEven
		h.DLT645ClientHandler.Size = 8
		h.DLT645ClientHandler.Logger = log.New(os.Stdout, "rs485: ", log.LstdFlags)

		h.timeOut = paras.TimeOut
		//fmt.Printf("timeOut : %d\n", h.timeOut.Milliseconds())
		// h.DLT645ClientHandler.Logger = nil
		h.run = 0
	} else {
		return dstate.ERROR
	}
	return dstate.SUCCESS
}

func (h *Handler) DeInit() int {
	return dstate.SUCCESS
}

func (h *Handler) autoconnect() int {
	if h.run == 1 {
		return dstate.SUCCESS
	}
	if h.l.Add(time.Second * 3).After(time.Now()) {
		return dstate.ERROR
	}
	if h.c != nil {
		if h.run == 0 {
			err := h.c.Open()
			if err == nil {
				h.run = 1
				h.l = time.Now()
				return dstate.SUCCESS
			} else {
				h.c.Close()
				err := h.c.Open()
				if err == nil {
					h.run = 1
					h.l = time.Now()
					return dstate.SUCCESS
				}
			}
		}
	}
	return dstate.ERROR
}

// 建立客户端
func (h *Handler) Connect() int {
	if h.c == nil {
		if runtime.GOOS == "windows" {
			h.DLT645ClientHandler.Name = "\\\\.\\" + h.DLT645ClientHandler.Name
		}
		client := NewClient(&h.DLT645ClientHandler)
		h.c = client
	}
	return dstate.SUCCESS
}

// 断连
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

func addfull(m_id string) string {
	m_id_full := ""
	m_id_len := len(m_id)
	for i := m_id_len; i < 12; i++ {
		m_id_full = m_id_full + "0"
	}
	m_id_full = m_id_full + m_id
	//转换配组需要
	if len(m_id_full) == 12 && m_id_full[6:12] == "999999" {
		m_id_full = "999999999999"
	}
	return m_id_full
}

func (h *Handler) WriteWords(memoryArea string, address uint16, data []uint16, m_id string) error {
	newdata := utilstool.Uint16ToUint8Slice(data)
	return h.WriteBytes(memoryArea, address, newdata, m_id)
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
	// 0x04是指写 0x01是指读
	//m_id:指灯号
	//memoryArea:指令类别 "c125" 单灯控制调光 ，"c127" 按组
	// _, err := h.c.SetData(addfull(m_id), memoryArea, 0x04, data)
	//默认是写命令
	ci := byte(0x04)
	if memoryArea == "0x08" {
		//假设是校准时间的指令变更改0x08
		ci = 0x08
		memoryArea = ""
	}
	fullmid := addfull(m_id)
	_, err := h.c.SetData(fullmid, memoryArea, ci, utilstool.ReverseByteArray(data))
	time.Sleep(h.timeOut / 2)
	if fullmid == "999999999999" {
		return nil
	}
	if err != nil {
		return nil
	}
	return err
}

func (h *Handler) WriteBits(string, uint16, byte, []bool, string) error {
	//无效接口
	return nil
}

func (h *Handler) readCache(memoryArea string, address uint16, readCount uint16, m_id string) error {
	if h.c == nil {
		return errors.New("please init")
	}
	if h.autoconnect() != dstate.SUCCESS {
		return errors.New("please connect")
	}
	if h.m_id == m_id && h.memory_area == memoryArea && h.cache_index <= int(address) {
		return nil
	}

	data, err := h.c.ReadData(addfull(m_id), memoryArea, 0x01)
	// time.Sleep(h.timeOut / 2)
	time.Sleep(h.timeOut)
	if err != nil {
		logtool.Handler.Warn("com : %s speed : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
			h.DLT645ClientHandler.Name, h.DLT645ClientHandler.Baud, err, m_id,
			address, h.cache_len, memoryArea)
		// h.run = 2
		return err
	} else {
		//logtool.Handler.Info("ok com : %s speed : %d ,lost err : %+v, m_id %s,address : %d h.cache_len : %d memoryArea : %s",
		//	h.DLT645ClientHandler.Name, h.DLT645ClientHandler.Baud, err, m_id,
		//	address, h.cache_len, memoryArea)
	}
	h.cache_index = 0
	h.cache_buf = utilstool.ReverseByteArray(data)
	// h.cache_buf = data
	h.m_id = m_id
	h.memory_area = memoryArea
	// fmt.Printf("readCache src[%d] : %02x\n",len(h.cache_buf), h.cache_buf)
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
	realcount := readCount * 2

	if int(realstart)+int(realcount) > len(h.cache_buf) {
		return []uint16{}, errors.New("please check input")
	}
	// fmt.Printf("ReadWords : %02x\n", h.cache_buf)
	// fmt.Printf("realstart : %d l: %d\n", realstart, realcount)
	// fmt.Printf("ReadWords read : %02x\n", h.cache_buf[realstart:realstart+int(realcount)])
	realbuf := []uint16{}
	for i := int(realstart); i < realstart+int(realcount); i = i + 2 {
		realbuf = append(realbuf, uint16(uint16(h.cache_buf[i])<<8)+uint16(h.cache_buf[i+1]))
		//realbuf = append(realbuf, uint16(uint16(h.cache_buf[i]))+uint16(h.cache_buf[i+1])<<8)
	}
	// fmt.Printf("ReadWords : %02x\n", h.cache_buf)
	return realbuf, err
}

func (h *Handler) ReadBytes(memoryArea string, address uint16, readCount uint16, m_id string) ([]byte, error) {
	h.m.Lock()
	defer h.m.Unlock()
	if h.autoconnect() != dstate.SUCCESS {
		return []byte{}, errors.New("please connect")
	}
	err := h.readCache(memoryArea, address, readCount, m_id)
	if err != nil {
		return []byte{}, err
	}
	if len(h.cache_buf) < int(address+readCount) {
		return []byte{}, errors.New("not have byte")
	}
	// fmt.Printf("ReadBytes : %02x\n", h.cache_buf)
	realstart := int(address) - int(h.cache_index)
	return h.cache_buf[realstart : realstart+int(readCount)], err
}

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

	data := h.cache_buf[int(address)-int(h.cache_index)]

	rdata := make([]bool, readCount)
	for i := int(bitOffset); i < (int(readCount) + int(bitOffset)); i++ {
		rdata[i-int(bitOffset)] = (bool)((int(data) >> i & 0x01) != 0)
	}
	return rdata, err
}

func (h *Handler) SetCache(cache_len int) int {
	if cache_len < 1 {
		cache_len = 1
	}
	if cache_len > 122 {
		cache_len = 122
	}
	if !h.cache_flag {
		h.cache_len = cache_len
		h.cache_buf = make([]uint8, h.cache_len)
		h.cache_index = dstate.Default_Buff_INDEX
		h.cache_flag = true
	}

	return dstate.SUCCESS
}

func (h *Handler) ReloadCache() int {
	h.m.Lock()
	defer h.m.Unlock()
	h.cache_index = dstate.Default_Buff_INDEX
	h.m_id = ""
	return dstate.SUCCESS
}

// // 写数据 DI为标识编码
// func (h *Handler) SetData(addr string, DI string, data []byte) ([]byte, error) {
// 	h.m.Lock()
// 	defer h.m.Unlock()
// 	if h.autoconnect() != dstate.SUCCESS {
// 		return []byte{}, errors.New("please connect")
// 	}
// 	r, err := h.c.SetData(addr, DI, 0x08, data)
// 	if err != nil {
// 		return []byte{}, err
// 	}
// 	return r, nil
// }

// // 设置组播地址
// func (h *Handler) SetAddr(addr string, groupNo int) ([]byte, error) {
// 	h.m.Lock()
// 	defer h.m.Unlock()
// 	h.Connect()
// 	// bytes := []byte(strconv.FormatInt(int64(groupNo), 10))
// 	bytes := make([]byte, 1)
// 	bytes[0] = byte(groupNo)
// 	//fmt.Println(bytes)
// 	// C035状态参数：设置灯控器物理组号
// 	r, err := h.c.SetData(addr, "c035", 0x04, bytes)
// 	if err != nil {
// 		return []byte{}, err
// 	}
// 	return r, nil
// }

// // 读取设备地址
// func (h *Handler) ReadAddr() (string, error) {
// 	h.m.Lock()
// 	defer h.m.Unlock()
// 	h.Connect()
// 	r, err := h.c.ReadAddr()
// 	if err != nil {
// 		return "", err
// 	}
// 	return r, nil
// }

// // 读数据 DI为标识编码
// func (h *Handler) ReadData(addr string, DI string) ([]byte, error) {
// 	h.m.Lock()
// 	defer h.m.Unlock()
// 	h.Connect()
// 	r, err := h.c.ReadData(addr, DI, 0x01)
// 	if err != nil {
// 		return []byte{}, err
// 	}
// 	return r, nil
// }

// func updateState(state []byte, i int, value byte) {
// 	if i >= 0 && i < len(state) {
// 		state[i] = value
// 	} else {
// 		return
// 	}
// }

// // 广播调光
// func (h *Handler) SendMulticast(groupNo int, value byte) int {
// 	h.m.Lock()
// 	defer h.m.Unlock()
// 	h.Connect()
// 	addr := "999999999999"
// 	state := []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
// 	updateState(state, groupNo, value)
// 	fmt.Println(state)
// 	_, err := h.c.SetData(addr, "c127", 0x04, state)
// 	if err != nil {
// 		return dstate.ERROR
// 	}
// 	return dstate.SUCCESS
// }

// // 单灯调光
// func (h *Handler) LightControl(addr string, value byte) int {
// 	h.m.Lock()
// 	defer h.m.Unlock()
// 	h.Connect()
// 	// state := []byte{0x00, 0xCD}
// 	// updateState(state, 0, value)
// 	_, err := h.c.SetData(addr, "c125", 0x04, []byte{value, 0x00})
// 	if err != nil {
// 		return dstate.ERROR
// 	}
// 	return dstate.SUCCESS
// }
