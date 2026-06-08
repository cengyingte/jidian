package manage

import (
	"time"
	"yldetection/internal/noqM"
)

func getStopIndex(code string) string {
	return code + "_wait_stop"
}

func getCmdIndex(code string) string {
	return code + "_cmd_stop"
}

func WaitIndexStop(code string) bool {
	index := getStopIndex(code)
	subch := noqM.GetChanStr(index)
	defer noqM.DelChanStr(index, subch)

	var reload bool
	v, ok := <-subch
	if ok {
		v.Result <- nil
		if r, ok2 := v.Obj.(bool); ok2 {
			reload = r
		}
	}
	return reload
}

func SendIndexStop(code string, reload bool) bool {
	index := getStopIndex(code)
	return noqM.PubMsgStrTimeout(index, reload, time.Second)
}

// func SendIndexCmd(code string, cmd string) bool {
// 	index := getCmdIndex(code)
// 	return noqM.PubMsgStrTimeout(index, cmd, time.Second)
// }

func SendIndexCmd(code string, key string, value string) bool {
	index := getCmdIndex(code)
	return noqM.PubMsgStrTimeout(
		index,
		map[string]string{
			key: value,
		},
		time.Second,
	)
}

func WaitIndexCmdAndStop(code string) (ch_type VALUETYPE, value map[string]string) {
	stop_index := getStopIndex(code)
	stop_ch := noqM.GetChanStr(stop_index)
	defer noqM.DelChanStr(stop_index, stop_ch)

	cmd_index := getCmdIndex(code)
	cmd_ch := noqM.GetChanStr(cmd_index)
	defer noqM.DelChanStr(cmd_index, cmd_ch)

	select {
	case v, ok := <-stop_ch:
		if ok {
			v.Result <- nil
			if r, ok2 := v.Obj.(bool); ok2 {
				if r {
					ch_type = VALUETYPE_STOP
				} else {
					ch_type = VALUETYPE_RELOAD
				}
				return
			}
		}
	case v, ok := <-cmd_ch:
		if ok {
			v.Result <- nil
			if r, ok2 := v.Obj.(map[string]string); ok2 {
				value = r
				ch_type = VALUETYPE_CMD
				return
			}
		}
	}
	return
}

func GetStopIndex(code string) string {
	return getStopIndex(code)
}
