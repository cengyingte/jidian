package models

import "fmt"

//根据key的值读取value的值
func ReadTable(section string, key string) string {
	return conf.String(fmt.Sprintf("%s::%s", section, key))
}

//根据key去操作value
func WriteTable(section string, key string, value string) {
	if ReadTable(section, key) != value {
		conf.Set(fmt.Sprintf("%s::%s", section, key), value)
		//conf.SaveConfigFile(confiPath)
	}
}

//保存到文件
func SaveTableToFile() {
	conf.SaveConfigFile(confiPath)
}
