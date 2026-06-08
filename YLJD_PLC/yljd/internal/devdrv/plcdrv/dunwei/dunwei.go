package dunwei

import (
	"errors"
	"io"
	"runtime"
	"strconv"
	"sync"
	"time"
	"yljd/internal/devdrv/dstate"
	"yljd/pkg/logtool"
	"yljd/pkg/utilstool"

	serial "github.com/tarm/goserial"
)

type Handler struct {
	// ip       string
	// dst_port int
	com   string
	speed uint
	//timeOut time.Duration
	// m_id    uint8

	c io.ReadWriteCloser

	run int //0:第一次连接 1:连接成功 2:连接失败请重连
	m   sync.Mutex
	l   time.Time //记录上一次连接的时间

	cache_buf   []uint16 // 缓存
	cache_index int      // 起始位 0xffffffff的时候需要去重新读取
	cache_len   int      // 大小  最大1024,最小32字节
	cache_flag  bool
	//processedData []byte // 存储处理后的数据
	processedData *SafeMap // 存储处理后的数据
}

// NewHandler 新建对象
func NewHandler() *Handler {
	return &Handler{
		l: time.Now().Add(-5 * time.Second),
	}
}

func (h *Handler) Init(p interface{}) int {
	paras, ok := p.(dstate.ModbusDrv)
	if ok {
		h.com = paras.Com
		h.speed = paras.Speed
		// h.timeOut = paras.TimeOut
		h.run = 0
		h.processedData = &SafeMap{
			// data: make(map[string]item),
			data: make(map[string]*item),
			// 单位：毫秒 1000ms = 1s
			timeout: paras.TimeOut,
		}
	} else {
		return dstate.ERROR
	}
	return dstate.SUCCESS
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
	h.DisConnect()
	return dstate.SUCCESS
}
func (h *Handler) Connect() int {
	if h.c == nil {
		var url string
		// if utils.GetPlatform() == utils.Windows {
		// 	return "以太网"
		// }
		if runtime.GOOS == "windows" {
			url = "\\\\.\\" + h.com
		} else {
			url = h.com
		}
		conf := &serial.Config{Name: url, Baud: int(h.speed)}
		c, err := serial.OpenPort(conf)
		if err != nil {
			// logtool.Handler.Info("com : %s speed : %d ,lost err : %+v", h.com, h.speed, err)
			return dstate.ERROR
		}
		h.c = c

		if h.run == 0 {
			// logtool.Handler.Info("task begins")
			go h.task()
		}
		h.run = 1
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
	if h.c == nil {
		return errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()

	return nil
}
func (h *Handler) WriteBytes(memoryArea string, address uint16, data []byte, m_id string) error {
	if h.c == nil {
		return errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()

	return nil
}

func (h *Handler) WriteBits(memoryArea string, address uint16, bitOffset byte, data []bool, m_id string) error {
	if h.c == nil {
		return errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()

	return nil
}

func (h *Handler) ReadWords(memoryArea string, address uint16, readCount uint16, m_id string) ([]uint16, error) {
	h.m.Lock()
	defer h.m.Unlock()
	return []uint16{}, nil
}

func (h *Handler) ReadBytes(memoryArea string, address uint16, readCount uint16, m_id string) ([]byte, error) {
	h.m.Lock()
	defer h.m.Unlock()

	// 序列号m_id
	status := h.processedData.Get(m_id)
	//logtool.Handler.Info("ReadBits status %d ", status)
	return []byte{status}, nil

}

func (h *Handler) ReadBits(memoryArea string, address uint16, bitOffset byte, readCount uint16, m_id string) ([]bool, error) {
	// 取消使用接口
	h.m.Lock()
	defer h.m.Unlock()
	if int(bitOffset)+int(readCount) > 16 {
		return []bool{}, errors.New("please check input")
	}
	return []bool{}, nil
	// 忽略实际的读取逻辑，直接返回一个元素全部为 true 的布尔数组
	// rdata := make([]bool, readCount)
	// for i := 0; i < int(readCount); i++ {
	// 	logtool.Handler.Info("ReadBits is true ", i)
	// 	rdata[i] = true
	// }
	// return rdata, nil

	// 序列号m_id
	// status := h.processedData.Get(m_id)
	// logtool.Handler.Info("ReadBits status %d ", status)
	// return []bool{status}, nil
}

// 对数据的过滤，只保留通过crc7校验的数据
func (h *Handler) task() {
	cache := make([]byte, 0)
	cache_lan := 0
	offset := 0
	calc_temp := make([]byte, 4)

	r_buf := make([]byte, 128)

	for {
		n, err := h.c.Read(r_buf)
		if err != nil {
			break
		}
		if n > 0 {
			//logtool.Handler.Info("rec : %02x", r_buf[:n])

			cache = append(cache, r_buf[0:n]...)
			cache_lan = len(cache)
			offset = 0
			for i := 0; i < cache_lan; i++ {
				//剩余大于4
				if cache_lan-i >= 4 {
					calc_temp[0] = cache[i]
					calc_temp[1] = cache[i+1]
					calc_temp[2] = cache[i+2]
					calc_temp[3] = cache[i+3] & 0b10000000
					value := calc_temp[3] >> 7
					//logtool.Handler.Info("calc %02x", calc_temp)
					if utilstool.Crc_7(calc_temp)|value<<7 == cache[i+3] {
						//校验通过，更新心跳
						// h.heartBeat.UpdateLastActiveTime(string(calc_temp[:3]))

						calc_str := strconv.Itoa(utilstool.BytesToInt(calc_temp[:3]))
						h.processedData.Set(calc_str, value)
						// 打印dunwei序列号和状态
						logtool.Handler.Info("dunwei %s ,value %d ", calc_str, value)

						offset = i + 4
						i = offset - 1

						//最后一包才回复
						if i+1 == cache_lan {
							h.c.Write(cache[offset-4 : offset])
							// h.processedData = cache[offset-4 : offset]
						}
					}
				} else {
					break
				}
			}
			// logtool.Handler.Info("offset %d", offset)
			// logtool.Handler.Info("cache %02x", cache)
			cache = cache[offset:]
			// logtool.Handler.Info("cache %02x", cache)
		}
	}
}
