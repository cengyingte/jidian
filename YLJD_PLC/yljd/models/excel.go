package models

import (
	"fmt"
	"reflect"
	"strconv"
	"yljd/pkg/logtool"

	"github.com/xuri/excelize/v2"
)

func StrctToSlice(r interface{}) []string {
	v := reflect.ValueOf(r)
	ss := make([]string, v.NumField()+2)
	for i := range ss {
		if i < 3 {
			ss[i] = fmt.Sprintf("%v", v.Field(0).Field(i))
		} else {
			ss[i] = fmt.Sprintf("%v", v.Field(i-2))
		}
	}
	return ss
}

func ExportExcel(devices []DeviceTable, nodes []NodeTable, registers []RegisterTable, filepath string) {
	f := excelize.NewFile()
	defer f.Close()
	var err error
	// 将表头写入到第一行
	r1 := []interface{}{
		"id",
		"创建时间",
		"修改时间",
		// "删除时间",
		"device_name",
		"device_description(描述)",
		"device_userdata(自定义数据,唯一)",
		"device_type(设备种类)",

		"opc_url(opc通信的url)",

		"sites_ip(IP设备的地址)",
		"sites_port(IP设备的端口)",

		"uart(RS485设备的串口号)",
		"baud(RS485设备的波特率)",
		"modbus_id(modbus设备的id)",
	}

	f.SetSheetRow("Sheet1", "A1", &r1)
	f.SetColWidth("Sheet1", "A", (string)('A'+len(r1)), 30)
	for i := 0; i < len(devices); i++ {
		axis := "A" + strconv.Itoa(i+2)
		row := StrctToSlice(devices[i])
		f.SetSheetRow("Sheet1", axis, &row)
	}
	f.SetSheetName("Sheet1", "device_table")

	//第二章表
	_, err = f.NewSheet("Sheet2")
	if err != nil {
		return
	}
	// 将表头写入到第一行
	r2 := []string{
		"id",
		"创建时间",
		"修改时间",
		// "删除时间",
		"node_name",
		"node_description(描述)",
		"node_userdata(自定义数据,唯一)",
		"channel_number(或通道号)",
		"comm_id",

		"device_userdata",
	}
	f.SetSheetRow("Sheet2", "A1", &r2)
	f.SetColWidth("Sheet2", "A", (string)('A'+len(r2)), 30)
	for i := 0; i < len(nodes); i++ {
		axis := "A" + strconv.Itoa(i+2)
		row := StrctToSlice(nodes[i])
		f.SetSheetRow("Sheet2", axis, &row)
	}
	f.SetSheetName("Sheet2", "node_table")

	//第三章表
	_, err = f.NewSheet("Sheet3")
	if err != nil {
		return
	}
	r3 := []string{
		"id",
		"创建时间",
		"修改时间",
		// "删除时间",
		"register_name",
		"register_description(描述)",
		"register_userdata(自定义数据,唯一)",
		"register_type(类型)",

		"register_index(起点)",
		"register_num(个数)",
		"register_bit(第几bit)",
		"register_unit(单位)",
		"register_cycle(周期)",
		"register_limit(权限)",

		"scaling_factor(比例因子)",
		"deadband(死区)",
		"data_id",

		"device_userdata",
		"node_userdata",
	}
	f.SetSheetRow("Sheet3", "A1", &r3)
	f.SetColWidth("Sheet3", "A", (string)('A'+len(r3)), 30)
	for i := 0; i < len(registers); i++ {
		axis := "A" + strconv.Itoa(i+2)
		row := StrctToSlice(registers[i])
		f.SetSheetRow("Sheet3", axis, &row)
	}
	// 将表头写入到第一行
	f.SetSheetName("Sheet3", "register_table")

	// 根据指定路径保存文件 *.xlsx
	if err := f.SaveAs(filepath); err != nil {
		logtool.Handler.Warn("excel save err : %+v", err)
		return
	}
}
