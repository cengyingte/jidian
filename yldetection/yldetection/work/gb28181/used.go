package gb28181

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"

	"gitee.com/wulalade/hwpack/loglog"
)

func getStdoutText(r io.Reader) (stdout []string) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if lineOut := scanner.Text(); lineOut != "" {
			stdout = append(stdout, lineOut)
		}
	}
	return stdout
}

// func delete_extra_space(s string) string {
// 	//删除字符串中的多余空格，有多个空格时，仅保留一个空格
// 	s1 := strings.Replace(s, "	", " ", -1)       //替换tab为空格
// 	regstr := "\\s{2,}"                          //两个及两个以上空格的正则表达式
// 	reg, _ := regexp.Compile(regstr)             //编译正则表达式
// 	s2 := make([]byte, len(s1))                  //定义字符数组切片
// 	copy(s2, s1)                                 //将字符串复制到切片
// 	spc_index := reg.FindStringIndex(string(s2)) //在字符串中搜索
// 	for len(spc_index) > 0 {                     //找到适配项
// 		s2 = append(s2[:spc_index[0]+1], s2[spc_index[1]:]...) //删除多余空格
// 		spc_index = reg.FindStringIndex(string(s2))            //继续在字符串中搜索
// 	}
// 	return string(s2)
// }

func GetBash(execCmd string) ([]string, error) {

	cmd := exec.Command("bash", "-c", execCmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		//loglog.Handler.Warn("cmd out pipe produced err")
		return nil, err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		//loglog.Handler.Warn("cmd out err produced")
		return nil, err
	}

	err = cmd.Start()
	if err != nil {
		//loglog.Handler.Warn("cmd failed to start")
		return nil, err
	}

	data := getStdoutText(stdout)
	if errOut := getStdoutText(stderr); errOut != nil {
		return nil, fmt.Errorf(strings.Join(errOut, " "))
	}

	cmd.Wait()
	return data, err

}

func GetPathDiskUsed(path string) (int, error) {
	var temp int
	execCmd := fmt.Sprintf("du -sm %s | cut -f 1", path)
	temps, err := GetBash(execCmd)
	if err != nil {
		return temp, err
	}
	if len(temps) > 0 {

		temp, err = strconv.Atoi(temps[0])

	}
	return temp, err
}

// func RemovePathUsed(path string, stream string, count int) error {
// 	if count <= 0 {
// 		count = 1
// 	}
// 	// execCmd := fmt.Sprintf("ls -rt %s | head -n %d | xargs rm -rf", path, count)
// 	// execCmd := fmt.Sprintf("ls -rt %s | head -n %d", path, count)
// 	execCmd := fmt.Sprintf("ls -rt %s", path)
// 	paths, err := GetBash(execCmd)
// 	if err != nil {
// 		return err
// 	}
// 	reallen := len(paths)
// 	if reallen < 1 {
// 		//没有文件夹直接退出
// 		return errors.New("not found")
// 	}
// 	//loglog.Handler.Info("path : %s,count : %d,reallen :%d,%v\n", path, count, reallen, paths)
// 	//当要删除的超出限制,做限制
// 	if reallen < count && reallen != 1 {
// 		count = reallen - 1
// 	}
// 	//区分是否只剩下一个文件夹
// 	// if count != reallen || count != 1 {
// 	if reallen != 1 {
// 		// //先删除数据库
// 		// for i := 0; i < count; i++ {
// 		// 	models.RecordsRemove(stream, getLastName(paths[i]), 300)
// 		// }
// 		execCmd2 := "rm -rf"
// 		for i := 0; i < count; i++ {
// 			execCmd2 = execCmd2 + " " + path + "/" + paths[i]
// 		}
// 		_, err = GetBash(execCmd2)
// 		loglog.Handler.Info(execCmd2)
// 		return err
// 	} else {
// 		//删除最后一天的数据前面十个视频
// 		execCmd3 := fmt.Sprintf("cd %s && ls -rt %s | head -n %d | xargs rm -rf", path+"/"+paths[0], path+"/"+paths[0], 10)
// 		_, err = GetBash(execCmd3)
// 		loglog.Handler.Info(execCmd3)
// 		return err
// 	}
// }

func RemovePathUsed(path string, count int) error {
	if count <= 0 {
		count = 1
	}
	// execCmd := fmt.Sprintf("ls -rt %s | head -n %d | xargs rm -rf", path, count)
	execCmd := fmt.Sprintf("ls -rt %s | head -n %d", path, count)
	paths, err := GetBash(execCmd)
	if err != nil {
		return err
	}
	reallen := len(paths)
	if reallen < 1 {
		//没有文件夹直接退出
		return errors.New("not found")
	}
	//当要删除的超出限制,做限制
	// if reallen < count && reallen != 1 {
	// 	count = reallen - 1
	// }
	//区分是否只剩下一个文件夹
	// if count != reallen {
	execCmd2 := "rm -rf"
	for _, p := range paths {
		execCmd2 = execCmd2 + " " + path + p
	}
	loglog.Handler.Info("do %s", execCmd2)
	_, err = GetBash(execCmd2)
	return err
	// } else {
	// 	//删除最后一天的数据前面一千个
	// 	execCmd3 := fmt.Sprintf("cd %s && ls -rt %s | head -n %d | xargs rm -rf", path+paths[0], path+paths[0], 1000)
	// 	loglog.Handler.Info("do %s", execCmd3)
	// 	_, err = GetBash(execCmd3)
	// 	return err
	// }
}
