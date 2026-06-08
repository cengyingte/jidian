package autocreat

import (
	"fmt"
	"os/exec"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
)

func smallMP4(ffmpegPath string, inputFileTxt string, outputFilePath string, timeout_interval int, K int) error {
	if ffmpegPath == "" {
		if utils.GetPlatformValue() == utils.Windows {
			ffmpegPath = "ffmpeg.exe"
		} else {
			ffmpegPath = "ffmpeg"
		}
	}
	if timeout_interval == 0 {
		timeout_interval = 20
	}
	if timeout_interval < 5 {
		timeout_interval = 5
	}
	//ffmpeg -i input.mp4 -b:v 1000k output.mp4
	//ffmpeg -i input.mp4 -c:v libx264 -crf 23 output.mp4
	cmd := exec.Command(
		ffmpegPath,
		"-i", inputFileTxt,
		// "-b:v", fmt.Sprintf("%dK", K),
		"-c:v", "libx264",
		"-crf", fmt.Sprintf("%d", int(float64(100-K)/100*51)%51),
		"-y",
		outputFilePath,
	)
	loglog.Handler.Info("cmd : %v", cmd.Args)

	errChan := make(chan error, 1)
	// 启动命令执行
	go func() {
		err := cmd.Run()
		errChan <- err
		// err := cmd.Start()
		// if err == nil {
		// 	err = cmd.Wait()
		// }
		// errChan <- err
	}()

	// 监控命令执行超时
	timeout := time.After(time.Duration(timeout_interval) * time.Second) //
	select {
	case err := <-errChan:
		if err != nil && err.Error() != "exit status 1" {
			return fmt.Errorf("Error executing ffmpeg: %v", err)
		}
	case <-timeout:
		// 超时终止命令
		if err := cmd.Process.Kill(); err != nil {
			return fmt.Errorf("Failed to kill ffmpeg process: %v", err)
		}
		// // 等待进程结束
		// _, ok := <-errChan
		// return fmt.Errorf("ffmpeg execution timed out %v", ok)
	}

	return nil
}
