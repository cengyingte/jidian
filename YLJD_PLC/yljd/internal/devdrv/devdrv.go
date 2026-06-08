package devdrv

type DevDrv interface {
	Init(interface{}) int
	DeInit() int
	Connect() int
	DisConnect() int
	GetState() int
	Version() (string, string)

	// WriteWords(byte, uint16, []uint16, uint8) error
	// WriteBytes(byte, uint16, []byte, uint8) error
	// WriteBits(byte, uint16, byte, []bool, uint8) error
	// ReadWords(byte, uint16, uint16, uint8) ([]uint16, error)
	// ReadBytes(byte, uint16, uint16, uint8) ([]byte, error)
	// ReadBits(byte, uint16, byte, uint16, uint8) ([]bool, error)

	WriteWords(string, uint16, []uint16, string) error
	WriteBytes(string, uint16, []byte, string) error
	WriteBits(string, uint16, byte, []bool, string) error
	ReadWords(string, uint16, uint16, string) ([]uint16, error)
	ReadBytes(string, uint16, uint16, string) ([]byte, error)
	ReadBits(string, uint16, byte, uint16, string) ([]bool, error)

	SetCache(int) int
	ReloadCache() int
}
