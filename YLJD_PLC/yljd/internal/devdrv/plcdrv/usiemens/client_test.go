package usiemens

import (
	"fmt"
	"testing"
)

func TestS7Client(t *testing.T) {

	// t.Logf("err : %v\n", err)
	t.Logf("start : %s\n", "123")
	url := fmt.Sprintf("%s:%d", "10.96.84.129", 102)
	//url := fmt.Sprintf("%s", "127.0.0.1")
	h := NewTCPClientHandlerWithConnectTypeWithLocalTSAP(url, 104, 3, 3, 0x1000)
	//h := NewTCPClientHandlerWithConnectTypeWithLocalTSAP(url, 104, 3, 3, 0x0100)
	if h == nil {
		t.Logf("NewTCPClientHandler err\n")
		return
	}
	h.Connect()
	c := NewClient(h)
	buf := make([]byte, 10)
	err := c.AGReadDB(1, 160, 10, buf)
	if err != nil {
		t.Errorf("AGReadDB err %v\n", err)
		return
	}
	t.Logf("AGReadDB buf %02x\n", buf)
}
