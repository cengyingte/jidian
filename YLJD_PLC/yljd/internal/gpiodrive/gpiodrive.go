package gpiodrive

import (
	"fmt"
	"os"
)

//gpio驱动
const (
	sYSFS_GPIO_DIR         = "/sys/class/gpio"
	sYSFS_GPIOEXPORT_DIR   = sYSFS_GPIO_DIR + "/export"
	sYSFS_GPIOUNEXPORT_DIR = sYSFS_GPIO_DIR + "/unexport"
	IN                     = "in"
	OUT                    = "out"
)

/*****************************************
******************输出*******************
*OUT1 			81
*OUT2			72
*OUT3			128
*OUT4			88
*OUT5			89
*OUT6			68
*OUT7			71
*OUT8			90
*****************************************/

/*****************************************
******************输入*******************
*IN1 			81
*IN2			72
*IN3			128
*IN4			88
*IN5			89
*IN6			68
*IN7			71
*IN8			90
*****************************************/

func Export(gpio int) error {
	gpioPath := fmt.Sprintf("%s/gpio%d", sYSFS_GPIO_DIR, gpio)
	if _, err := os.Stat(gpioPath); !os.IsNotExist(err) {
		return nil
	}

	file, err := os.OpenFile(sYSFS_GPIOEXPORT_DIR, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(fmt.Sprintf("%d", gpio))
	if err != nil {
		return err
	}
	return nil
}

func UnExport(gpio int) error {
	gpioPath := fmt.Sprintf("%s/gpio%d", sYSFS_GPIO_DIR, gpio)
	if _, err := os.Stat(gpioPath); os.IsNotExist(err) {
		return nil
	}

	file, err := os.OpenFile(sYSFS_GPIOUNEXPORT_DIR, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(fmt.Sprintf("%d", gpio))
	if err != nil {
		return err
	}
	return nil
}

func SetDirection(gpio int, direction string) error {

	file, err := os.OpenFile(fmt.Sprintf("%s/gpio%d/direction", sYSFS_GPIO_DIR, gpio), os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(direction)

	if err != nil {
		return err
	}
	return nil
}

func SetValue(gpio int, value int) error {

	file, err := os.OpenFile(fmt.Sprintf("%s/gpio%d/value", sYSFS_GPIO_DIR, gpio), os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer file.Close()

	if value > 0 {
		_, err = file.WriteString("1")
	} else {
		_, err = file.WriteString("0")
	}
	if err != nil {
		return err
	}
	return nil
}

func GetValue(gpio int) (int, error) {

	file, err := os.OpenFile(fmt.Sprintf("%s/gpio%d/value", sYSFS_GPIO_DIR, gpio), os.O_RDONLY, 0)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	var ch [1]byte
	_, err = file.Read(ch[0:])
	if err != nil {
		return 0, err
	}
	if string(ch[0]) != "0" {
		return 1, nil
	}
	return 0, nil
}
