package zlmedia

type on_mk_media_publish_func_go func(ip string) (string, int, int)

var on_mk_media_publish_func_go_do on_mk_media_publish_func_go = nil
