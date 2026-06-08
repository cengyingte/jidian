package main

import (
	"fmt"
	"time"
	"yljd/internal/devdrv/dstate"
	"yljd/internal/devdrv/plcdrv/urs485"
)

func main() {
	fmt.Println("=== RS485 Modbus RTU 测试程序 ===")

	// 1. 创建 urs485 Handler 实例
	h := urs485.NewHandler()

	// 2. 初始化参数 (完全匹配用户提供的图片配置)
	// 通讯口: RS485(COM1) -> "COM1"
	// 波特率: 9600
	// 校验位: None (代码中默认为 NONE)
	// 数据位: 8 (代码中默认为 8)
	// 停止位: 1 (代码中默认为 1)
	// 超时时间: 设置为 1 秒
	h.Init(dstate.ModbusDrv{
		Com:     "COM1",
		Speed:   9600,
		TimeOut: 1 * time.Second,
	})

	// 3. 执行连接
	fmt.Println("正在连接到 COM1...")
	if res := h.Connect(); res != dstate.SUCCESS {
		fmt.Printf("连接失败，错误代码: %d\n", res)
		return
	}
	defer h.DisConnect()
	fmt.Println("连接指令已发送。")

	// 4. 设置缓存 (可选，根据 urs485.go 的实现，读取会经过缓存)
	h.SetCache(32)

	// 5. 读取测试
	// 根据图片：设备ID 为 2
	slaveID := "2"
	// 尝试读取 Holding Register (功能码 03)，对应 memoryArea 为 "3"
	// 地址 address 从 0 开始，读取 2 个寄存器
	memoryArea := "3"
	address := uint16(0)
	readCount := uint16(2)

	fmt.Printf("\n--- 开始读取测试 ---\n")
	fmt.Printf("Slave ID: %s, 区域: %s, 地址: %d, 数量: %d\n", slaveID, memoryArea, address, readCount)

	data, err := h.ReadWords(memoryArea, address, readCount, slaveID)
	if err != nil {
		fmt.Printf("读取失败: %v\n", err)
	} else {
		fmt.Printf("读取成功! 返回数据: %v\n", data)
	}

	// 6. 写入测试 (可选，如果需要测试写入请取消注释)
	/*
		fmt.Printf("\n--- 开始写入测试 ---\n")
		writeData := []uint16{123, 456}
		err = h.WriteWords(memoryArea, address, writeData, slaveID)
		if err != nil {
			fmt.Printf("写入失败: %v\n", err)
		} else {
			fmt.Println("写入成功!")
		}
	*/

	fmt.Println("\n=== 测试结束 ===")
}
