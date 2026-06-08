package flow

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"yldetection/models/jd"
	"yldetection/models/mmmm"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
	"gorm.io/gorm"
)

type DataDevicenNode struct {
	ssss string

	Id_str string `json:"id"`
	ID     uint   `json:"ID"`
	Code   string `json:"code"`
	Name   string `json:"name"`

	NoTrack bool `json:"NoTrack"` //是否启用

	DeviceDescription string `gorm:"column:ai_device_type_description"  json:"ai_device_type_description"` // 设备描述
	DeviceUserdata    string `gorm:"column:ai_device_type_userdata"  json:"ai_device_type_userdata"`       // 设备用户信息
	DeviceType        string `gorm:"column:ai_device_type_type"  json:"ai_device_type_type"`               // 设备用户类型
	DeviceOpcUrl      string `gorm:"column:ai_device_type_opc_url"  json:"ai_device_type_opc_url"`         // opc的url
	DeviceSitesIp     string `gorm:"column:ai_device_type_sites_ip"  json:"ai_device_type_sites_ip"`       // 配置的IP
	DeviceSitesPort   uint16 `gorm:"column:ai_device_type_sites_port"  json:"ai_device_type_sites_port"`   // 配置的端口
	DeviceUart        string `gorm:"column:ai_device_type_uart"  json:"ai_device_type_uart"`               // 串口号码
	DeviceBaud        int    `gorm:"column:ai_device_type_baud"  json:"ai_device_type_baud"`               // 串口波特率
	DeviceMaxCache    int    `gorm:"column:ai_device_type_max_cache"  json:"ai_device_type_max_cache"`     // max_cache最大缓存数
	DeviceTimeout     int    `gorm:"column:ai_device_type_timeout"  json:"ai_device_type_timeout"`         // 读取间隔
	DeviceRack        string `gorm:"column:ai_device_type_rack"  json:"ai_device_type_rack"`               // plc机架号
	DeviceSlot        uint16 `gorm:"column:ai_device_type_slot"  json:"ai_device_type_slot"`               // plc插槽号
}

func (j *JSONData) device_crc(db *gorm.DB, ai_scene_id uint, wantCellType string) []DataDevicenNode {
	var arrys []DataDevicenNode
	for i := 0; i < len(j.Cells); i++ {
		if wantCellType != "" {
			if j.Cells[i].CellType == wantCellType {
				//新建所有的device
				if wantCellType == CellType_DeviceNode {
					var u DataDevicenNode
					err := JSONDecode(JSONEncode(j.Cells[i].Data), &u)
					if err == nil {
						loglog.Handler.Info("device %+v", u)
						//添加成设备号
						device := jd.DeviceTable{
							Enable:            !u.NoTrack,
							DeviceDescription: u.DeviceDescription,
							DeviceUserdata:    u.DeviceUserdata,
							DeviceType:        jd.Device_Type(u.DeviceType),
							OpcUrl:            u.DeviceOpcUrl,
							SitesIp:           u.DeviceSitesIp,
							SitesPort:         u.DeviceSitesPort,
							Uart:              u.DeviceUart,
							Baud:              u.DeviceBaud,
							MaxCache:          u.DeviceMaxCache,
							Timeout:           u.DeviceTimeout,
							Rack:              u.DeviceRack,
							Slot:              u.DeviceSlot,
						}
						device.Create(db)
						u.ssss = j.Cells[i].Id
						arrys = append(arrys, u)
					}
				}
			}
		}
	}
	return arrys
}

type DataNodeNode struct {
	Id_str string `json:"id"`
	ID     uint   `json:"ID"`
	Code   string `json:"code"`
	Name   string `json:"name"`

	NoTrack bool `json:"NoTrack"` //是否启用

	NodeDescription string `gorm:"column:ai_node_type_description"  json:"ai_node_type_description"` // 节点描述
	NodeUserdata    string `gorm:"column:ai_node_type_userdata"  json:"ai_node_type_userdata"`       // 节点用户信息

	NodeModbusId string `gorm:"column:ai_node_type_modbus_id"  json:"ai_node_type_modbus_id"` // modbus的id序列号

	TableData []mmmm.AiNodeTypeMapOneToOne `json:"tableData"` //表单
}

func isOk(alltargets []string, now string) bool {
	for i := 0; i < len(alltargets); i++ {
		if alltargets[i] == now {
			return true
		}
	}
	return false
}

func (j *JSONData) node_crc(db *gorm.DB, ai_scene_id uint, wantCellType string, arrys []DataDevicenNode) {

	for i := 0; i < len(arrys); i++ {
		// targets := j.camera_finds(arrys[i].Id_str)
		targets := j.camera_finds(arrys[i].ssss)
		if len(targets) == 0 {
			loglog.Handler.Info("targets %v", targets)
			continue
		}
		for k := 0; k < len(j.Cells); k++ {
			if j.Cells[k].CellType == CellType_NodeNode {
				//是在src下面的数据
				if !isOk(targets, j.Cells[k].Id) {
					// loglog.Handler.Info("node %v,j.Cells[k].Id %v", targets, j.Cells[k].Id)
					continue
				}
				//添加node
				var u DataNodeNode
				err := JSONDecode(JSONEncode(j.Cells[k].Data), &u)
				if err == nil {
					loglog.Handler.Info("node %+v", u)
					node, err := jd.GetNodeByUser(db, u.NodeUserdata, false)
					if err != nil {
						//新增node节点
						node.NodeDescription = u.NodeDescription
						node.NodeUserdata = u.NodeUserdata
						node.FormIndex = u.Code
						node.FormDevice = arrys[i].DeviceUserdata
						node.ModbusId = u.NodeModbusId
						node.Enable = !u.NoTrack
						node.Create(db)
					}
					//寄存器新增
					for l := 0; l < len(u.TableData); l++ {
						platform_userdata := strings.ToUpper(u.TableData[l].Value)
						_, err = jd.GetPlatformByUser(db, platform_userdata, false)
						if err != nil {
							loglog.Handler.Info("GetPlatformByUser [%s] not found err: %v ", platform_userdata, err)
							//没有就新增
							err = jd.Create_Platform_V3(db, u.TableData[l].Remarks, platform_userdata, u.Code,
								u.TableData[l].UpStatus, u.TableData[l].MapOneToOne, u.TableData[l].Unit, u.TableData[l].Factor)
							if err != nil {
								loglog.Handler.Info("Create_Platform_V3 [%s] err: %v ", platform_userdata, err)
							}
						}
						register_userdata := node.NodeUserdata + "_" + platform_userdata
						//去添加
						register, err := jd.GetRegisterByUser(db, register_userdata)
						if err != nil {
							register.Enable = true
							register.RegisterDescription = register_userdata
							register.RegisterUserdata = register_userdata

							register.RegisterType = jd.Register_Type(u.TableData[l].RegisterType)
							if u.TableData[l].ModbusId != "" {
								register.ModbusId = u.TableData[l].ModbusId
							} else if node.ModbusId != "" {
								register.ModbusId = node.ModbusId
							}
							register.RegName = u.TableData[l].RegName
							register.RegType = u.TableData[l].RegType
							register.DataType = jd.Reg_DataType(u.TableData[l].DataType)
							register.RegisterIndex = u.TableData[l].RegisterIndex
							register.RegisterNum = u.TableData[l].RegisterNum
							register.RegisterBit = u.TableData[l].RegisterBit
							register.RegisterBitNum = u.TableData[l].RegisterBitNum
							register.RegisterCycle = u.TableData[l].RegisterCycle
							register.RegisterLimit = jd.Register_LIMIT(u.TableData[l].RegisterLimit)
							register.Negation = u.TableData[l].Negation
							register.Enable = !u.TableData[l].Disable

							register.DeviceUserdata = arrys[i].DeviceUserdata
							register.NodeUserdata = node.NodeUserdata
							register.PlatformUserdata = platform_userdata
							register.Create(db)
						}
					}
				} else {
					loglog.Handler.Info("node des %+v,src :%s", err, JSONEncode(j.Cells[k].Data))
				}

			}
		}
	}
}

func di_add(aiScene *mmmm.AiScene) {
	err := mmmm.DeleteAiModelLabelByAiSceneID(aiScene.ID)
	if err != nil {
		loglog.Handler.Info("di_add remove : %v", err)
	}
	if aiScene.Source == "" {
		return
	}
	dir := utils.GetWorkPath() + "/etc/jd/" + fmt.Sprintf("%d/", aiScene.ID)
	nowtime := time.Now()
	name := fmt.Sprintf("%s_%02d%02d%02d", nowtime.Format(time.DateOnly), nowtime.Hour(), nowtime.Minute(), nowtime.Second()) + ".db"
	db, err := jd.NewJdDb(dir, name)
	if err != nil {
		loglog.Handler.Warn("NewJdDb err: %v", err)
		return
	}

	// var index int = 0
	var jsondata JSONData
	// var nextId string
	err = JSONDecode([]byte(aiScene.Source), &jsondata)
	if err == nil {
		//创建device设备
		arrys := jsondata.device_crc(db, aiScene.ID, CellType_DeviceNode)
		//创建node设备
		jsondata.node_crc(db, aiScene.ID, CellType_NodeNode, arrys)
	}
	// if err == nil {
	// 	nextId = jsondata.device_crc(aiScene.ID, &index, CellType_CameraTask, "")
	// 	loglog.Handler.Info("one nextId %s", nextId)
	// 	for nextId != "" {
	// 		nextId = jsondata.camera_crc(aiScene.ID, &index, "", nextId)
	// 		loglog.Handler.Info(" nextId %s", nextId)
	// 	}
	// }
	// // loglog.Handler.Info("jsondata %+v", jsondata)
	// new, err := mmmm.GetAiModelLabelByAiSceneID(aiScene.ID)
	// loglog.Handler.Info("jsondata %+v", string(JSONEncode(new)))
}

const BASH = "sh"

func getLatestFile(targetDir, fileType string, fileName *string, fileSize *int64) error {
	// 组装shell命令
	shellCmd := fmt.Sprintf("ls -t %s%s 2>/dev/null | head -n 1", targetDir, fileType)

	// 执行shell命令
	cmd := exec.Command(BASH, "-c", shellCmd)
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to execute shell command: %v", err)
	}

	result := strings.TrimSpace(string(output))

	if result == "" {
		return fmt.Errorf("not found")
	}

	// 提取文件名
	var fileobj string
	if strings.HasPrefix(result, targetDir) {
		fileobj = result
	} else {
		fileobj = filepath.Join(targetDir, result)
	}

	// 获取文件大小
	fileInfo, err := os.Stat(fileobj)
	if err != nil {
		return fmt.Errorf("failed to get file info: %v", err)
	} else {
		//文件存在在解析文件名字
		idx := len(targetDir)
		*fileName = fileobj[idx:]
	}
	*fileSize = fileInfo.Size()

	return nil
}

func DiGetNewDbfile(id int) (string, error) {
	var filebase64 string
	var err error
	dir := utils.GetWorkPath() + "/etc/jd/" + fmt.Sprintf("%d/", id)
	var fileName string
	var fileSize int64
	err = getLatestFile(dir, "*.db", &fileName, &fileSize)
	if err != nil {
		return filebase64, err
	}
	filebyte, err := os.ReadFile(dir + "/" + fileName)
	if err != nil {
		return filebase64, err
	}
	filebase64 = base64.StdEncoding.EncodeToString(filebyte)
	return filebase64, err
}
