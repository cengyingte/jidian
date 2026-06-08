package umodbus

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"time"
	"yljd/internal/devdrv/dstate"

	// "github.com/simonvetter/modbus"
	"github.com/goburrow/modbus"
	// "github.com/things-go/go-modbus"
)

type Handler struct {
	ip       string
	dst_port int

	// c *modbus.ModbusClient
	h *modbus.TCPClientHandler
	c modbus.Client
	m sync.Mutex
}

// NewHandler 新建对象
func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) autoConnect() error {
	// err := h.c.Open()
	// if err != nil {
	// 	return
	// }
	// h.c.Connect()
	// fmt.Println("autoConnect")
	err := h.h.Connect()
	if err != nil {
		h.c = nil
		h.h.Close()
		return err
	}
	if h.c == nil {
		h.c = modbus.NewClient(h.h)
	}
	return nil
}

func (h *Handler) Init(p interface{}) int {
	paras, ok := p.(dstate.ModbusDrv)
	if ok {
		h.ip = paras.Ip
		h.dst_port = paras.Dst_port
	} else {
		return dstate.ERROR
	}
	return dstate.SUCCESS
}
func (h *Handler) DeInit() int {
	return dstate.SUCCESS
}
func (h *Handler) Connect() int {
	if h.h == nil {
		// c, err := modbus.NewClient(&modbus.ClientConfiguration{
		// 	URL: fmt.Sprintf("tcp://%s:%d", h.ip, h.dst_port),
		// })
		h.h = modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", h.ip, h.dst_port))
		h.h.Timeout = time.Second * 2
		// h.h.Timeout = time.Second * 1
		// h.h.IdleTimeout = time.Second * 10
	}
	return dstate.SUCCESS
}

func (h *Handler) DisConnect() int {
	if h.h != nil {
		h.h.Close()
	}
	return dstate.SUCCESS
}

func (h *Handler) GetState() int {
	h.m.Lock()
	defer h.m.Unlock()
	if h.c == nil {
		return dstate.CONNECTERROR
	}

	return dstate.SUCCESS
}
func (h *Handler) Version() (string, string) {
	return "", ""
}

func (h *Handler) WriteWords(memoryArea byte, address uint16, data []uint16) error {
	if h.h == nil {
		return errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()
	err := h.autoConnect()
	if err != nil {
		return errors.New("please wait init")
	}
	databyte := make([]byte, 2*len(data))
	for i := 0; i < len(data); i++ {
		binary.BigEndian.PutUint16(databyte[i*2:(i+1)*2], data[i])
	}
	_, err = h.c.WriteMultipleRegisters(address, uint16(len(databyte)), databyte)
	if err != nil {
		h.h.Close()
	}
	// err := h.c.WriteWords(memoryArea, address, data)
	return err
}
func (h *Handler) WriteBytes(memoryArea byte, address uint16, data []byte) error {
	if h.h == nil {
		return errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()
	err := h.autoConnect()
	if err != nil {
		return errors.New("please wait init")
	}
	// err := h.c.WriteBytes(memoryArea, address, data)
	// err := h.c.WriteBytes(address, data)
	_, err = h.c.WriteMultipleRegisters(address, uint16(len(data)), data)
	if err != nil {
		h.h.Close()
	}
	return err
}

func (h *Handler) WriteBits(memoryArea byte, address uint16, bitOffset byte, data []bool) error {
	if h.h == nil {
		return errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()
	err := h.autoConnect()
	if err != nil {
		return errors.New("please wait init")
	}
	// err := h.c.WriteBits(memoryArea, address, bitOffset, data)
	//err := h.c.WriteCoils(address, data)
	_, err = h.c.WriteSingleCoil(address, uint16(boolToInt(data)))
	if err != nil {
		h.h.Close()
	}
	return err
	// return nil
}

func (h *Handler) ReadWords(memoryArea byte, address uint16, readCount uint16) ([]uint16, error) {
	if h.h == nil {
		return []uint16{}, errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()
	err := h.autoConnect()
	if err != nil {
		return []uint16{}, errors.New("please wait init")
	}
	// data, err := h.c.ReadWords(memoryArea, address, readCount)
	//03 modbus.HOLDING_REGISTER
	//04 modbus.INPUT_REGISTER
	// data, err := h.c.ReadRegisters(address, readCount, modbus.RegType(memoryArea))
	data16 := make([]uint16, readCount)
	data, err := h.c.ReadHoldingRegisters(address, uint16(readCount*2))
	if err != nil {
		h.h.Close()
	}
	if len(data) == int(2*readCount) {
		for i := 0; i < int(readCount); i++ {
			binary.BigEndian.Uint16(data[i*2 : (i+1)*2])
		}
	}

	return data16, err
}

func (h *Handler) ReadBytes(memoryArea byte, address uint16, readCount uint16) ([]byte, error) {
	if h.h == nil {
		return []byte{}, errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()
	err := h.autoConnect()
	if err != nil {
		return []byte{}, errors.New("please wait init")
	}
	// data, err := h.c.ReadBytes(memoryArea, address, readCount)
	//03 modbus.HOLDING_REGISTER 0
	//04 modbus.INPUT_REGISTER 1
	// data, err := h.c.ReadBytes(address, readCount, modbus.RegType(memoryArea))
	data, err := h.c.ReadHoldingRegisters(address, readCount)
	if err != nil {
		h.h.Close()
	}
	return data, err
}

func (h *Handler) ReadBits(memoryArea byte, address uint16, bitOffset byte, readCount uint16) ([]bool, error) {
	if h.h == nil {
		return []bool{}, errors.New("please init")
	}
	h.m.Lock()
	defer h.m.Unlock()
	err := h.autoConnect()
	if err != nil {
		return []bool{}, errors.New("please wait init")
	}
	// if int(bitOffset)+int(readCount) > 16 {
	// 	return []bool{}, errors.New("please check input")
	// }

	// data, err := h.c.ReadCoils(address, 16)
	// return data[int(bitOffset) : int(bitOffset)+int(readCount)], err
	// data, err := h.c.ReadCoil(address)
	// return []bool{data}, err
	var databool []bool
	data, err := h.c.ReadHoldingRegisters(address, readCount)
	if err != nil {
		h.h.Close()
	}
	if len(data) >= 1 {
		databool = append(databool, intValueToBool(int(data[0])))
	}
	return databool, err
}
