package models

type Register_Type string

const (
	RegisterType_None    Register_Type = ""        //未设置
	RegisterType_IODisc  Register_Type = "IODisc"  //按位
	RegisterType_IOByte  Register_Type = "IOByte"  //按byte 无符号
	RegisterType_IOChar  Register_Type = "IOChar"  //按byte 有符号
	RegisterType_IOWord  Register_Type = "IOWord"  //2个字节(1 BYTE) 无符号
	RegisterType_IOShort Register_Type = "IOShort" //2个字节(2 BYTE) 有符号
	RegisterType_IODWord Register_Type = "IODWord" //4个字节(4 BYTE)
	RegisterType_IOFloat Register_Type = "IOFloat" //4个字节(4 BYTE) 0x00
	RegisterType_IOLong  Register_Type = "IOLong"  //4个字节(4 BYTE) 0x00

	RegisterType_IOAnyByte Register_Type = "IOAnyByte" //按byte 无符号 任意的数量
)

type Reg_DataType string

const (
	RegDataType_None  Reg_DataType = ""      //
	RegDataType_BIT   Reg_DataType = "BIT"   //1bit
	RegDataType_BYTE  Reg_DataType = "BYTE"  //1个字节
	RegDataType_SHORT Reg_DataType = "SHORT" //2个字节
	RegDataType_FLOAT Reg_DataType = "FLOAT" //4个字节 浮点
	RegDataType_LONG  Reg_DataType = "LONG"  //4个字节

	RegDataType_AnyByte Reg_DataType = "AnyByte" //任意的数量
)

// type Reg_Name string

// const (
// 	RegName_None   Reg_Name = ""       //未设置
// 	RegName_4      Reg_Name = "4"      //
// 	RegName_0      Reg_Name = "0"      //
// 	RegName_PLC_D  Reg_Name = "plc_D"  //D：数据区；
// 	RegName_PLC_H  Reg_Name = "plc_H"  //H：保持继电器；
// 	RegName_PLC_A  Reg_Name = "plc_A"  //A：是模拟通道；
// 	RegName_PLC_IO Reg_Name = "plc_IO" //IO：输入输出点；
// 	RegName_PLC_W  Reg_Name = "plc_W"  //W：内部继电器；
// 	RegName_PLC_C  Reg_Name = "plc_C"  //C：计数器；
// 	RegName_PLC_T  Reg_Name = "plc_T"  //T：定时器；
// 	RegName_PLC_CF Reg_Name = "plc_CF" //CF：系统标记
// )

type Register_LIMIT int

const (
	Register_LIMIT_READ           Register_LIMIT = 1 //读
	Register_LIMIT_WRITE          Register_LIMIT = 2 //写
	Register_LIMIT_READ_AND_WRITE Register_LIMIT = 3 //读写
)
