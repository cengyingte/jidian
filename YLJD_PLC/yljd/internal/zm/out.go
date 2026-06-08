package zm

import "yljd/models"

func AddNodeDection(node *models.NodeTable) {
	if node.FormIndex == "Photometer" {
		//光照度
		node.FormIndex = "Photometer"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddGZY(node.FormDevice, node)
		}
	} else if node.FormIndex == "lightingCircuits" {
		//百城的电表,电表类需要转成低压回路进行保存
		// node.FormIndex = "DYHL"
		node.FormIndex = "lightingCircuits"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddDb(node.FormDevice, node)
		}
	} else if node.FormIndex == "qs300Circuits" {
		//qs300多功能电表
		node.FormIndex = "qs300Circuits"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddQsDb(node.FormDevice, node)
		}
	} else if node.FormIndex == "humiture" {
		//86壳温湿度变送器
		node.FormIndex = "humiture"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddhumitureDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "fireAlarm" {
		//RMFD3剩余电流式电气火灾监控探测器
		node.FormIndex = "fireAlarm"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddFireDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "ethModbusI32" {
		//ETH-MODBUS-I32多回路采集模块
		node.FormIndex = "ethModbusI32"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddethDB(node.FormDevice, node, []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"})
		}
	} else if node.FormIndex == "upsBattery" {
		//upsBattery ups电池
		node.FormIndex = "upsBattery"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			// AddUPS(node.FormDevice, node)
			AddUPS_V2(node.FormDevice, node)
		}
	} else if node.FormIndex == "gd_qt" {
		//gd_qt 工地的气体
		node.FormIndex = "gd_qt"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			Add_qt(node.FormDevice, node)
		}
	} else if node.FormIndex == "bc_dd" {
		//bc_dd 百城的单灯控制
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddlightDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "zsd" {
		//zsd 指示灯
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddzsdDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "xhd" {
		//xhd 信号灯
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddxhdDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "KBXSB" {
		//KBXSB 限速板
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddxspDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "zm" {
		//zm 疏港照明
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddzmDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "ctm" {
		//ctm 车通卷帘门
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddctmDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "covi" {
		// covi 能见度检测器
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddcoviDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "ws" {
		// ws 风向风速检测器
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			AddwsDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "loli_lo" {
		// loli 光强检测器 洞外
		node.FormDevice = "loli"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			Addloli_lo_sDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "loli_li" {
		// loli 光强检测器 洞内
		node.FormDevice = "loli"
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			Addloli_li_sDB(node.FormDevice, node)
		}
	} else if node.FormIndex == "fj" {
		// fj 风机控
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			Add_FJcontrol(node.FormDevice, node)
		}
	} else if node.FormIndex == "fj_ruihuaying" {
		// fj 风机控 瑞华赢段
		_, err := node.Create()
		if err != nil {
			return
		}
		if node.FormDevice != "" {
			Add_FJcontrol_ruihuaying(node.FormDevice, node)
		}
	} else {
		_, err := node.Create()
		if err != nil {
			return
		}
	}
}
