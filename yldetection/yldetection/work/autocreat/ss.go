package autocreat

import (
	"fmt"
	"os/exec"
	"time"

	"gitee.com/wulalade/hwpack/loglog"
	"gitee.com/wulalade/hwpack/utils"
)

func copyMP4(ffmpegPath string, inputFilePath string, outputFilePath string, timeout_interval int) error {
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
	cmd := exec.Command(
		ffmpegPath,
		"-fflags", "+genpts",
		"-i", inputFilePath,
		"-c", "copy",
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
	loglog.Handler.Info("time : %v", time.Duration(timeout_interval)*time.Second)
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

func sliceMP4(ffmpegPath string, inputFilePath string, outputFilePath string, ss int, timeout_interval int) error {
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
	cmd := exec.Command(
		ffmpegPath,
		"-fflags", "+genpts",
		"-i", inputFilePath,
		"-ss", fmt.Sprintf("%d", ss),
		"-c", "copy",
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
	loglog.Handler.Info("time : %v", time.Duration(timeout_interval)*time.Second)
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

func secondsToHMS(seconds int) string {
	duration := time.Duration(seconds) * time.Second
	hms := fmt.Sprintf("%02d:%02d:%02d", int(duration.Hours()), int(duration.Minutes())%60, int(duration.Seconds())%60)
	return hms
}

func sliceMP4withTT(ffmpegPath string, inputFilePath string, outputFilePath string, ss int, tt int, timeout_interval int) error {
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
	cmd := exec.Command(
		ffmpegPath,
		"-fflags", "+genpts",
		"-i", inputFilePath,
		"-ss", secondsToHMS(ss),
		"-t", secondsToHMS(tt),
		"-c", "copy",
		// "-c:v", "copy",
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
	//loglog.Handler.Info("time : %v", time.Duration(timeout_interval)*time.Second)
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

func concatMP4(ffmpegPath string, inputFileTxt string, outputFilePath string, timeout_interval int) error {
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
	cmd := exec.Command(
		ffmpegPath,
		"-f", "concat",
		"-safe", "0",
		"-i", inputFileTxt,
		"-c", "copy",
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
