package zlmedia

/*
#cgo CXXFLAGS:   --std=c++14
#cgo CPPFLAGS:   -I ./include/
#cgo !windows  LDFLAGS:  -L ./lib/ -lmk_api
#include "mk_mediakit.h"
typedef void (API_CALL *on_mk_media_changed)(int regist, const mk_media_source sender);
typedef void (API_CALL *on_mk_media_publish)(const mk_media_info url_info, const mk_publish_auth_invoker invoker, const mk_sock_info sender);
typedef void (API_CALL *on_mk_media_play)(const mk_media_info url_info, const mk_auth_invoker invoker, const mk_sock_info sender);
typedef void (API_CALL *on_mk_media_not_found)(const mk_media_info url_info, const mk_sock_info sender);
typedef void (API_CALL *on_mk_media_no_reader)(const mk_media_source sender);
typedef void (API_CALL *on_mk_http_request)(const mk_parser parser, const mk_http_response_invoker invoker, int *consumed, const mk_sock_info sender);
typedef void (API_CALL *on_mk_http_access)(const mk_parser parser, const char *path, int is_dir, const mk_http_access_path_invoker invoker, const mk_sock_info sender);
typedef void (API_CALL *on_mk_http_before_access)(const mk_parser parser, char *path, const mk_sock_info sender);
typedef void (API_CALL *on_mk_rtsp_get_realm)(const mk_media_info url_info, const mk_rtsp_get_realm_invoker invoker, const mk_sock_info sender);
typedef void (API_CALL *on_mk_rtsp_auth)(const mk_media_info url_info, const char *realm, const char *user_name, int must_no_encrypt, const mk_rtsp_auth_invoker invoker, const mk_sock_info sender);
typedef void (API_CALL *on_mk_record_mp4)(const mk_mp4_info mp4);
typedef void (API_CALL *on_mk_shell_login)(const char *user_name, const char *passwd, const mk_auth_invoker invoker, const mk_sock_info sender);
typedef void (API_CALL *on_mk_flow_report)(const mk_media_info url_info, size_t total_bytes, size_t total_seconds, int is_player, const mk_sock_info sender);
//typedef void (API_CALL *on_mk_log)(int level, const char *file, int line, const char *function, const char *message);

extern void API_CALL on_mk_media_changed_cgo(int regist, const mk_media_source sender);
extern void API_CALL on_mk_media_publish_cgo(const mk_media_info url_info, const mk_publish_auth_invoker invoker, const mk_sock_info sender);
extern void API_CALL on_mk_media_play_cgo(const mk_media_info url_info, const mk_auth_invoker invoker, const mk_sock_info sender);
extern void API_CALL on_mk_media_not_found_cgo(const mk_media_info url_info, const mk_sock_info sender);
extern void API_CALL on_mk_media_no_reader_cgo(const mk_media_source sender);
extern void API_CALL on_mk_http_request_cgo(const mk_parser parser, const mk_http_response_invoker invoker, int *consumed, const mk_sock_info sender);
extern void API_CALL on_mk_http_access_cgo(const mk_parser parser, const char *path, int is_dir, const mk_http_access_path_invoker invoker, const mk_sock_info sender);
extern void API_CALL on_mk_http_before_access_cgo(const mk_parser parser, char *path, const mk_sock_info sender);
extern void API_CALL on_mk_rtsp_get_realm_cgo(const mk_media_info url_info, const mk_rtsp_get_realm_invoker invoker, const mk_sock_info sender);
extern void API_CALL on_mk_rtsp_auth_cgo(const mk_media_info url_info, const char *realm, const char *user_name, int must_no_encrypt, const mk_rtsp_auth_invoker invoker, const mk_sock_info sender);
extern void API_CALL on_mk_record_mp4_cgo(const mk_mp4_info mp4);
extern void API_CALL on_mk_shell_login_cgo(const char *user_name, const char *passwd, const mk_auth_invoker invoker, const mk_sock_info sender);
extern void API_CALL on_mk_flow_report_cgo(const mk_media_info url_info, size_t total_bytes, size_t total_seconds, int is_player, const mk_sock_info sender);
//extern void API_CALL on_mk_log_cgo(int level, const char *file, int line, const char *function, const char *message);
*/
import "C"

import (
	"unsafe"
)

func Mk_env_init(initName, sslName string) {
	initName_c := C.CString(initName)
	defer C.free(unsafe.Pointer(initName_c))

	sslName_c := C.CString(sslName)
	defer C.free(unsafe.Pointer(sslName_c))

	config := C.mk_config{
		ini:           initName_c,
		ini_is_path:   1,
		log_level:     0,
		log_mask:      C.LOG_CONSOLE,
		log_file_path: nil,
		log_file_days: 0,
		ssl:           sslName_c,
		ssl_is_path:   1,
		ssl_pwd:       nil,
		thread_num:    0,
	}
	C.mk_env_init(&config)
}

func Mk_stop_all_server() {
	C.mk_stop_all_server()
}

func Mk_http_server_start(port uint16, ssl int) {
	C.mk_http_server_start(C.ushort(port), C.int(ssl))
}

func Mk_rtsp_server_start(port uint16, ssl int) {
	C.mk_rtsp_server_start(C.ushort(port), C.int(ssl))
}

func Mk_rtmp_server_start(port uint16, ssl int) {
	C.mk_rtmp_server_start(C.ushort(port), C.int(ssl))
}

func Mk_rtp_server_start(port uint16) {
	C.mk_rtp_server_start(C.ushort(port))
}

func Mk_rtc_server_start(port uint16) {
	C.mk_rtc_server_start(C.ushort(port))
}

func Mk_events_listen() {

	events := C.mk_events{
		on_mk_media_changed:      (C.on_mk_media_changed)(unsafe.Pointer(C.on_mk_media_changed_cgo)),
		on_mk_media_publish:      (C.on_mk_media_publish)(unsafe.Pointer(C.on_mk_media_publish_cgo)),
		on_mk_media_play:         (C.on_mk_media_play)(unsafe.Pointer(C.on_mk_media_play_cgo)),
		on_mk_media_not_found:    (C.on_mk_media_not_found)(unsafe.Pointer(C.on_mk_media_not_found_cgo)),
		on_mk_media_no_reader:    (C.on_mk_media_no_reader)(unsafe.Pointer(C.on_mk_media_no_reader_cgo)),
		on_mk_http_request:       (C.on_mk_http_request)(unsafe.Pointer(C.on_mk_http_request_cgo)),
		on_mk_http_access:        (C.on_mk_http_access)(unsafe.Pointer(C.on_mk_http_access_cgo)),
		on_mk_http_before_access: (C.on_mk_http_before_access)(unsafe.Pointer(C.on_mk_http_before_access_cgo)),
		on_mk_rtsp_get_realm:     (C.on_mk_rtsp_get_realm)(unsafe.Pointer(C.on_mk_rtsp_get_realm_cgo)),
		on_mk_rtsp_auth:          (C.on_mk_rtsp_auth)(unsafe.Pointer(C.on_mk_rtsp_auth_cgo)),
		on_mk_record_mp4:         (C.on_mk_record_mp4)(unsafe.Pointer(C.on_mk_record_mp4_cgo)),
		on_mk_shell_login:        (C.on_mk_shell_login)(unsafe.Pointer(C.on_mk_shell_login_cgo)),
		on_mk_flow_report:        (C.on_mk_flow_report)(unsafe.Pointer(C.on_mk_flow_report_cgo)),
	}

	C.mk_events_listen(&events)
}
