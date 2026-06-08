package dlt645

import (
	"errors"
	"io"
	"time"
)

func ReadAtLeast(r io.Reader, buf []byte, min int, timeout time.Duration) (n int, err error) {
	if len(buf) < min {
		return 0, io.ErrShortBuffer
	}
	defer func() {
		if n >= min {
			err = nil
		} else if n > 0 && err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
	}()
	timeouflag := time.NewTimer(timeout)
	defer timeouflag.Stop()
	for {
		select {
		case <-timeouflag.C:
			err = errors.New("read timeout")
			return
		default:
			if n < min && err == nil {
				var nn int
				nn, err = r.Read(buf[n:])
				//需要先读到FE开头,非FE要去掉
				n += nn
			} else {
				return
			}
		}
	}
}

func ReadFull(r io.Reader, buf []byte, timeout time.Duration) (n int, err error) {
	return ReadAtLeast(r, buf, len(buf), timeout)
}
