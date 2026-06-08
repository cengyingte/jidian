package gps

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// getStdoutText reads out and concats string from io.Reader
func getStdoutText(r io.Reader) (stdout []string) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if lineOut := scanner.Text(); lineOut != "" {
			stdout = append(stdout, lineOut)
		}
	}
	return stdout
}
func getusbindex() (string, error) {

	cmd := exec.Command("lsusb")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}

	err = cmd.Start()
	if err != nil {
		return "", err
	}

	data := getStdoutText(stdout)
	if errOut := getStdoutText(stderr); len(errOut) > 0 {
		return "", fmt.Errorf(strings.Join(errOut, " "))
	}

	cmd.Wait()
	return strings.Join(data, " "), err

}
