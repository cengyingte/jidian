package autocreat

import (
	"bufio"
	"fmt"
	"os"
)

func saveParaToFile(paras []string, path string, name string) {

	//不存在创建目录
	if _, err := os.Stat(path); os.IsNotExist(err) {
		os.MkdirAll(path, os.ModePerm)
	}

	if _, err := os.Stat(path + "/" + name); !os.IsNotExist(err) {
		os.Remove(path + "/" + name)
	}

	file, err := os.OpenFile(path+"/"+name, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		return
	}
	defer file.Close()
	writer := bufio.NewWriter(file)

	for _, value := range paras {
		// writer.WriteString(value)
		// writer.WriteString("\r\n")
		writer.WriteString(fmt.Sprintf("file '%s'", value))
		writer.WriteString("\n")
	}
	writer.Flush()

}
