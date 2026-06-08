package platform

import "container/list"

type handlerT2 struct {
	post_chan  chan PushPara
	cache_list *list.List //队列，储存扫描的数据
	Imei       string     //唯一标志
	Url        string     //上传的url
}

var handler2 handlerT2
