package globe

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

func MD5String(v string) string {
	d := []byte(v)
	m := md5.New()
	m.Write(d)
	return hex.EncodeToString(m.Sum(nil))
}

func ReqMessagePack(t time.Time, msgType int, data interface{}) *MsgPack {

	pack := &MsgPack{}

	pack.Group, pack.ParkNo, pack.Imei = GetDeviceParas()
	pack.Timestamp = t.UnixMilli()
	pack.MsgType = msgType
	pack.SerialId = fmt.Sprintf("%s%s%d%d", pack.ParkNo, pack.Imei, pack.Timestamp, msgType)
	switch p := data.(type) {
	case string:
		pack.Data = p
	case []byte:
		pack.Data = string(p)
	default:
		dataBtyes, _ := json.Marshal(p)
		pack.Data = string(dataBtyes)
	}

	pack.Sign = MD5String(fmt.Sprintf("%s%s", pack.SerialId, pack.Data))

	return pack
}

func RspMessagePack(serialId string, t time.Time, msgType int, data *MsgRspData) *MsgPack {
	dataByte, _ := json.Marshal(data)
	pack := &MsgPack{}
	pack.Group, pack.ParkNo, pack.Imei = GetDeviceParas()
	pack.Timestamp = t.UnixMilli()
	pack.MsgType = msgType
	pack.SerialId = serialId
	pack.Data = string(dataByte)
	pack.Sign = MD5String(fmt.Sprintf("%s%s", pack.SerialId, pack.Data))

	return pack
}

func (m *MsgPack) ToBytes() []byte {
	mbyte, _ := json.Marshal(m)
	return mbyte
}

func (m *MsgPack) ToString() string {
	mbyte, _ := json.Marshal(m)
	return string(mbyte)
}

func DecodeMessagePack(date []byte) (*MsgPack, error) {
	var u MsgPack
	err := json.Unmarshal(date, &u)
	return &u, err
}

func DecodeMessageData(date []byte) (*MsgRspData, error) {
	var u MsgRspData
	err := json.Unmarshal(date, &u)
	return &u, err
}
