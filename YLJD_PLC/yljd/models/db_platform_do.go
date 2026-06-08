package models

func addFJ(form_index string) {
	//控制方式
	//第1位正转控制、第2位反转控制
	Create_Platform("风机运行状态控制", "SLFJYXZTKZ", form_index, "SLFJYXZTKZ", map[string]string{
		"131074": "4", //停止
		"65538":  "2", //反转
		"131073": "1", //正转
	})
	//第1位正转反馈、第2位反转反馈、第3位运行反馈、第4位故障反馈、第5位自动反馈
	Create_Platform("风机运行方式反馈", "SLFJYXFSFK", form_index, "status", map[string]string{
		"9": "2", //2：停止，3：正传，4：反转 5、故障
		"1": "3", //3正转
		"2": "4", //4反转
		// "10": "2", //故障
		"10": "5", //故障
	})
	Create_Platform("风机故障反馈", "SLFJGZFK", form_index, "fault", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("风机本地远程反馈", "SLFJBDYCFK", form_index, "localControl", map[string]string{
		"0": "1", //服务器认 0本地 1现场          1:手动（现场）；0:自动（远程
		"1": "0",
	})
	Create_Platform("风机运行时长反馈", "SLFJYXSCFK", form_index, "totalRunningTime", map[string]string{})

}

func addGeneral(form_index string) {

	Create_Platform("A相电压", "ua", form_index, "ua", map[string]string{})
	Create_Platform("B相电压", "ub", form_index, "ub", map[string]string{})
	Create_Platform("C相电压", "uc", form_index, "uc", map[string]string{})
	Create_Platform("平均相电压", "upAvg", form_index, "upAvg", map[string]string{})

	Create_Platform("AB线电压", "uab", form_index, "uab", map[string]string{})
	Create_Platform("BC线电压", "ubc", form_index, "ubc", map[string]string{})
	Create_Platform("AC线电压", "uac", form_index, "uac", map[string]string{})
	Create_Platform("平均线电压", "ulAvg", form_index, "ulAvg", map[string]string{})

	Create_Platform("A相电流", "ia", form_index, "ia", map[string]string{})
	Create_Platform("B相电流", "ib", form_index, "ib", map[string]string{})
	Create_Platform("C相电流", "ic", form_index, "ic", map[string]string{})
	Create_Platform("平均相电流", "ipAvg", form_index, "ipAvg", map[string]string{})

	Create_Platform("A相有功功率", "pa", form_index, "pa", map[string]string{})
	Create_Platform("B相有功功率", "pb", form_index, "pb", map[string]string{})
	Create_Platform("C相有功功率", "pc", form_index, "pc", map[string]string{})
	Create_Platform("三相有功功率", "pt", form_index, "pt", map[string]string{})

	Create_Platform("A相无功功率", "qa", form_index, "qa", map[string]string{})
	Create_Platform("B相无功功率", "qb", form_index, "qb", map[string]string{})
	Create_Platform("C相无功功率", "qc", form_index, "qc", map[string]string{})
	Create_Platform("三相无功功率", "qt", form_index, "qt", map[string]string{})

	Create_Platform("A相视在功率", "sa", form_index, "sa", map[string]string{})
	Create_Platform("B相视在功率", "sb", form_index, "sb", map[string]string{})
	Create_Platform("C相视在功率", "sc", form_index, "sc", map[string]string{})
	Create_Platform("三相视在功率", "st", form_index, "st", map[string]string{})

	Create_Platform("A相功率因数", "pfa", form_index, "pfa", map[string]string{})
	Create_Platform("B相功率因数", "pfb", form_index, "pfb", map[string]string{})
	Create_Platform("C相功率因数", "pfc", form_index, "pfc", map[string]string{})
	Create_Platform("总功率因数", "pf", form_index, "pf", map[string]string{})
	Create_Platform("频率", "fre", form_index, "fre", map[string]string{})

	Create_Platform("正向有功电能", "ep", form_index, "ep", map[string]string{})
	Create_Platform("反向有功电能", "rep", form_index, "rep", map[string]string{})
	Create_Platform("有功电能净值", "epNet", form_index, "epNet", map[string]string{})
	Create_Platform("有功电能总和", "sep", form_index, "sep", map[string]string{})
	Create_Platform("正向无功电能", "eq", form_index, "eq", map[string]string{})
	Create_Platform("反向无功电能", "req", form_index, "req", map[string]string{})
	Create_Platform("无功电能净值", "eqNet", form_index, "eqNet", map[string]string{})
	Create_Platform("无功电能总和", "seq", form_index, "seq", map[string]string{})
	Create_Platform("视在电能", "es", form_index, "es", map[string]string{})

	//一些特别的
	Create_Platform("计算中性线电流Inc", "in", form_index, "in", map[string]string{})
	Create_Platform("剩余电流", "ircd", form_index, "ircd", map[string]string{})
	Create_Platform("电压不平衡度", "uunb", form_index, "uunb", map[string]string{})
	Create_Platform("电流不平衡度", "iunb", form_index, "iunb", map[string]string{})

	Create_Platform("温度", "temperature", form_index, "temperature", map[string]string{})
	Create_Platform("湿度", "humidity", form_index, "humidity", map[string]string{})

	Create_Platform("尖正向有功电能", "spep", form_index, "spep", map[string]string{})
	Create_Platform("峰正向有功电能", "pep", form_index, "pep", map[string]string{})
	Create_Platform("平正向有功电能", "srep", form_index, "srep", map[string]string{})
	Create_Platform("谷正向有功电能", "opep", form_index, "opep", map[string]string{})

	Create_Platform("A相正向有功电能", "epa", form_index, "epa", map[string]string{})
	Create_Platform("A相反向有功电能", "repa", form_index, "repa", map[string]string{})
	Create_Platform("A相正向无功电能", "eqa", form_index, "eqa", map[string]string{})
	Create_Platform("A相反向无功电能", "reqa", form_index, "reqa", map[string]string{})
	Create_Platform("B相正向有功电能", "epb", form_index, "epb", map[string]string{})
	Create_Platform("B相反向有功电能", "repb", form_index, "repb", map[string]string{})
	Create_Platform("B相正向无功电能", "eqb", form_index, "eqb", map[string]string{})
	Create_Platform("B相反向无功电能", "reqb", form_index, "reqb", map[string]string{})
	Create_Platform("C相正向有功电能", "epc", form_index, "epc", map[string]string{})
	Create_Platform("C相反向有功电能", "repc", form_index, "repc", map[string]string{})
	Create_Platform("C相正向无功电能", "eqc", form_index, "eqc", map[string]string{})
	Create_Platform("C相反向无功电能", "reqc", form_index, "reqc", map[string]string{})

}

func addByq(form_index string) {
	Create_Platform("A相温度", "ta", form_index, "ta", map[string]string{})
	Create_Platform("B相温度", "tb", form_index, "tb", map[string]string{})
	Create_Platform("C相温度", "tc", form_index, "tc", map[string]string{})
	Create_Platform("D相温度", "td", form_index, "td", map[string]string{})

	Create_Platform("A相传感器故障", "CGQGZa", form_index, "CGQGZa", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("B相传感器故障", "CGQGZb", form_index, "CGQGZb", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("C相传感器故障", "CGQGZc", form_index, "CGQGZc", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("D相传感器故障", "CGQGZd", form_index, "CGQGZd", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})

	Create_Platform("风机开启", "FJKQ", form_index, "FJKQ", map[string]string{
		"0": "0", //0:正常；1:开启
		"1": "1",
	})
	Create_Platform("线包温度超温", "XBCW", form_index, "XBCW", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("跳闸信号", "TZ", form_index, "TZ", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})

	//DO控制相关的参数
	Create_Platform("合闸", "C_HZ", form_index, "C_HZ", map[string]string{
		"FF00FF00": "1", //1号协议 2号协议
		"00FF00FF": "2",
	})
	Create_Platform("分闸", "C_FZ", form_index, "C_FZ", map[string]string{
		"FF00FF00": "1", //1号协议 2号协议
		"00FF00FF": "2",
	})

	Create_Platform("C_FJSTOP", "C_FJSTOP", form_index, "C_FJSTOP", map[string]string{
		"FF00FF00": "1", //1号协议 2号协议
		"00FF00FF": "2",
	})
	Create_Platform("C_FJZZ", "C_FJZZ", form_index, "C_FJZZ", map[string]string{
		"FF00FF00": "1", //1号协议 2号协议
		"00FF00FF": "2",
	})
	Create_Platform("C_FJFZ", "C_FJFZ", form_index, "C_FJFZ", map[string]string{
		"FF00FF00": "1", //1号协议 2号协议
		"00FF00FF": "2",
	})
}

func addCF(form_index string) {
	Create_Platform("油压", "YY", form_index, "YY", map[string]string{})
	Create_Platform("水温", "SW", form_index, "SW", map[string]string{})
	Create_Platform("燃油油位", "RYYW", form_index, "RYYW", map[string]string{})
	Create_Platform("充电电压", "Vdc", form_index, "Vdc", map[string]string{})
	Create_Platform("电池电压", "VBAT", form_index, "VBAT", map[string]string{})
	Create_Platform("转速", "speed", form_index, "speed", map[string]string{})
	Create_Platform("L1电压", "VL1", form_index, "VL1", map[string]string{})
	Create_Platform("L2电压", "VL2", form_index, "VL2", map[string]string{})
	Create_Platform("L3电压", "VL3", form_index, "VL3", map[string]string{})
	Create_Platform("三相总功率", "PTT", form_index, "PTT", map[string]string{})
	Create_Platform("L1-L2电压", "VL1L2", form_index, "VL1L2", map[string]string{})
	Create_Platform("L2-L3电压", "VL2L3", form_index, "VL2L3", map[string]string{})
	Create_Platform("L3-L1电压", "VL3L1", form_index, "VL3L1", map[string]string{})
	Create_Platform("L1电流", "IL1", form_index, "IL1", map[string]string{})
	Create_Platform("L2电流", "IL2", form_index, "IL2", map[string]string{})
	Create_Platform("L3电流", "IL3", form_index, "IL3", map[string]string{})
	Create_Platform("L1功率", "PL1", form_index, "PL1", map[string]string{})
	Create_Platform("L2功率", "PL2", form_index, "PL2", map[string]string{})
	Create_Platform("L3功率", "PL3", form_index, "PL3", map[string]string{})
	Create_Platform("市电L1电压", "SDVL1", form_index, "SDVL1", map[string]string{})
	Create_Platform("市电L2电压", "SDVL2", form_index, "SDVL2", map[string]string{})
	Create_Platform("市电L3电压", "SDVL3", form_index, "SDVL3", map[string]string{})

	Create_Platform("市电L1-L2电压", "SDVL1L2", form_index, "SDVL1L2", map[string]string{})
	Create_Platform("市电L2-L3电压", "SDVL2L3", form_index, "SDVL2L3", map[string]string{})
	Create_Platform("市电L3-L1电压", "SDVL3L1", form_index, "SDVL3L1", map[string]string{})

	Create_Platform("总视在功率", "ZES", form_index, "ZES", map[string]string{})
	Create_Platform("平均功率因数", "PJGL", form_index, "PJGL", map[string]string{})
	Create_Platform("起动次数", "QDCS", form_index, "QDCS", map[string]string{})
	Create_Platform("发动机运行时间", "FDJYXTIME", form_index, "FDJYXTIME", map[string]string{})
	Create_Platform("接地电流", "IJD", form_index, "IJD", map[string]string{})
	Create_Platform("市电频率", "SDFRE", form_index, "SDFRE", map[string]string{})
	Create_Platform("发电机正向有功电能", "EP", form_index, "EP", map[string]string{})
	Create_Platform("发电机反向有功电能", "REP", form_index, "REP", map[string]string{})

	Create_Platform("发动机高水温普通报警", "GSW", form_index, "GSW", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("发动机低油压普通报警", "DYY", form_index, "DYY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("急停普通报警", "JT", form_index, "JT", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("过频普通报警", "GP", form_index, "GP", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("低频普通报警", "DP", form_index, "DP", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("超速普通报警", "CS", form_index, "CS", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("低速普通报警", "DS", form_index, "DS", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("蓄电池高电压普通报警", "XDCGY", form_index, "XDCGY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("蓄电池低电压普通报警", "XDCDY", form_index, "XDCDY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("过压普通报警", "GY", form_index, "GY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("低压普通报警", "DY", form_index, "DY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("转速传感器开路普通报警", "ZSQK", form_index, "ZSQK", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("转速传感器信号丢失普通报警", "ZSQD", form_index, "ZSQD", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("油压传感器故障普通报警", "YYGZ", form_index, "YYGZ", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("市电合闸失败普通报警", "CDHZ", form_index, "CDHZ", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("CAN ECU报警普通报警", "CE", form_index, "CE", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("低油位普通报警", "DYW", form_index, "DYW", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("过流普通报警", "GL", form_index, "GL", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("三相电流不平衡报警普通报警", "SXDL", form_index, "SXDL", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("超载报警普通报警", "CZ", form_index, "CZ", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("低燃油低开关量普通报警", "DRY", form_index, "DRY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("发机低水温普通报警", "DSW", form_index, "DSW", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
}

func addZLP(form_index string) {
	Create_Platform("合母电压", "UHM", form_index, "UHM", map[string]string{})
	Create_Platform("控母电压", "UKM", form_index, "UKM", map[string]string{})
	Create_Platform("控母电流", "IKM", form_index, "IKM", map[string]string{})
	Create_Platform("电池电压", "UDC", form_index, "UDC", map[string]string{})
	Create_Platform("电池电流", "IDC", form_index, "IDC", map[string]string{})
	Create_Platform("环境温度", "ZLP_Temperature", form_index, "temperature", map[string]string{})
	Create_Platform("母线负对地电压", "UMX", form_index, "UMX", map[string]string{})
	Create_Platform("母线过压", "MXGY", form_index, "MXGY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("母线欠压", "MXQY", form_index, "MXQY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("合母过压", "HMGY", form_index, "HMGY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("合母欠压", "HMQY", form_index, "HMQY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("控母过压", "KMGY", form_index, "KMGY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("控母欠压", "KMQY", form_index, "KMQY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
	Create_Platform("电池欠压", "DCQY", form_index, "DCQY", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
}

func addSB(form_index string) {
	Create_Platform("功率因数", "PF", form_index, "PF", map[string]string{})
	Create_Platform("零序电流", "ZC", form_index, "ZC", map[string]string{})
	Create_Platform("绝缘电阻", "IR", form_index, "IR", map[string]string{})
	Create_Platform("三相电流不平衡度", "TPH", form_index, "TPH", map[string]string{})
	Create_Platform("启动电流", "istart", form_index, "istart", map[string]string{})
	Create_Platform("启动时间", "QDTIME", form_index, "QDTIME", map[string]string{})
	Create_Platform("启动次数", "QDCS", form_index, "QDCS", map[string]string{})
	Create_Platform("脱口次数", "TKCS", form_index, "TKCS", map[string]string{})
	Create_Platform("运行时间", "RT", form_index, "RT", map[string]string{})
	Create_Platform("过热保护预警剩余时间", "GLTIME", form_index, "GLTIME", map[string]string{})
	Create_Platform("电动机状态", "EMstatus", form_index, "EMstatus", map[string]string{})
	Create_Platform("过载保护剩余散热时间", "GZTIME", form_index, "GZTIME", map[string]string{})
	Create_Platform("就地状态手/自动", "JD", form_index, "JD", map[string]string{
		"0": "0", //0:正常；1:故障
		"1": "1",
	})
}

func addYLZ(form_index string) {
	Create_Platform("压力值", "YL", form_index, "YL", map[string]string{})
}

func addYWZ(form_index string) {
	Create_Platform("液位值", "YWZ", form_index, "YWZ", map[string]string{})
	Create_Platform("水位", "SW", form_index, "SW", map[string]string{})
}

func addLLJ(form_index string) {
	Create_Platform("瞬时流量", "SSLL", form_index, "SSLL", map[string]string{})
	Create_Platform("瞬时流速", "SSLS", form_index, "SSLS", map[string]string{})
	Create_Platform("正向流量整数部分", "ZXLLZS", form_index, "ZXLLZS", map[string]string{})
	Create_Platform("正向流量", "ZXLL", form_index, "ZXLL", map[string]string{})

}

func addZM(form_index string) {
	Create_Platform("光照度", "gzd", form_index, "gzd", map[string]string{})

	Create_Platform("状态", "zt", form_index, "zt", map[string]string{})
	Create_Platform("EPP正向有功电能", "eppep", form_index, "eppep", map[string]string{})
	Create_Platform("EPN负向有功电能", "epnrep", form_index, "epnrep", map[string]string{})
	Create_Platform("EQP正向无功电能", "eqpeq", form_index, "eqpeq", map[string]string{})
	Create_Platform("EQN负向无功电能", "eqnreq", form_index, "eqnreq", map[string]string{})

	Create_Platform("WPP正向有功电能2", "wppEP2", form_index, "wppEP2", map[string]string{})
	Create_Platform("WPN负向有功电能2", "wpnREP2", form_index, "wpnREP2", map[string]string{})
	Create_Platform("WQP正向无功电能2", "wqpEQ2", form_index, "wqpEQ2", map[string]string{})
	Create_Platform("WQN负向无功电能2", "wqnREQ2", form_index, "wqnREQ2", map[string]string{})

}
func addzsd(form_index string) {
	// _, err := GetPlatformByUser("ZSD_CONTROL", false)
	// if err != nil {
	// 	Create_Platform("ZSD_CONTROL", "ZSD_CONTROL", form_index, "ZSD_CONTROL", map[string]string{
	// 		"18": "fb", //封闭
	// 		"10": "fx", //反向
	// 		"17": "tx", //通行
	// 		"20": "zx", //转向
	// 		"34": "bz", //被转
	// 	})
	// }
	// _, err = GetPlatformByUser("ZSD_FEEDBACK", false)
	// if err != nil {
	// 	Create_Platform("ZSD_FEEDBACK", "ZSD_FEEDBACK", form_index, "ZSD_FEEDBACK", map[string]string{
	// 		"18": "fb", //封闭
	// 		"10": "fx", //反向
	// 		"17": "tx", //通行
	// 		"20": "zx", //转向
	// 		"34": "bz", //被转
	// 	})
	// }

	// _, err = GetPlatformByUser("XHD_CONTROL", false)
	// if err != nil {
	// 	Create_Platform("XHD_CONTROL", "XHD_CONTROL", "", "XHD_CONTROL", map[string]string{
	// 		"1": "red",    //
	// 		"2": "yellow", //
	// 		"4": "green",  //
	// 		"8": "turn",   //
	// 	})
	// }
	// _, err = GetPlatformByUser("XHD_FEEDBACK", false)
	// if err != nil {
	// 	Create_Platform("XHD_FEEDBACK", "XHD_FEEDBACK", "", "XHD_FEEDBACK", map[string]string{
	// 		"0": "err",    //
	// 		"1": "red",    //
	// 		"2": "yellow", //
	// 		"4": "green",  //
	// 		"8": "turn",   //
	// 	})
	// }
}

func addDefaultMap() {

	//通用部分
	addGeneral("general")

	//风机部分
	addFJ("fj")

	//变压器
	addByq("变压器")

	//柴发
	addCF("柴发")

	//直流屏
	addZLP("直流屏")

	//水泵
	addSB("水泵")

	//压力计
	addYLZ("压力计")
	//液位计
	addYWZ("液位计")
	//流量计
	addLLJ("流量计")

	//zm
	addZM("zm")

	addzsd("zsd")
}
