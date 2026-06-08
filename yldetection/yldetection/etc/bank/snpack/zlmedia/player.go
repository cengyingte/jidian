package zlmedia

/*
#include <string.h>
#include <stdio.h>
#include "mk_mediakit.h"

#define MAX_PLAY_LEN (256)

typedef struct {
	char url[MAX_PLAY_LEN];
    int index;
    mk_player player;
    mk_decoder video_decoder;
    mk_swscale swscale;
} PlayContext;

void API_CALL on_track_frame_out(void *user_data, mk_frame frame) {
    PlayContext *user_ctx = (PlayContext *) user_data;
    mk_decoder_decode(user_ctx->video_decoder, frame, 1, 1);
}

void API_CALL on_frame_decode(void *user_data, mk_frame_pix frame) {
   	PlayContext *user_ctx = (PlayContext *) user_data;
    int w = mk_get_av_frame_width(mk_frame_pix_get_av_frame(frame));
    int h = mk_get_av_frame_height(mk_frame_pix_get_av_frame(frame));

// #if 1
//     int align = 32;
//     size_t pixel_size = 3;
//     size_t raw_linesize = w * pixel_size;
//     // 对齐后的宽度  [AUTO-TRANSLATED:f9bfe888]
//     // Aligned width
//     size_t aligned_linesize = (raw_linesize + align - 1) & ~(align - 1);
//     size_t total_size = aligned_linesize * h;
//     uint8_t* brg24 = malloc(total_size);
//     mk_swscale_input_frame(user_ctx->swscale, frame, brg24);
//     free(brg24);
// #else
//     // todo 此处转换为opencv对象  [AUTO-TRANSLATED:37358ee1]
//     // todo Convert to opencv object here
//     cv::Mat *mat = new cv::Mat();
//     mat->create(h, w, CV_8UC3);
//     mk_swscale_input_frame(ctx->swscale, frame,  (uint8_t *) mat->data);
// #endif
    // log_trace("decode frame output, pts:%d, w:%d, h:%d", mk_get_av_frame_dts(mk_frame_pix_get_av_frame(frame)), w, h);

	void callback_frame_play_func_go(int, mk_frame_pix, int, int);
	return callback_frame_play_func_go(user_ctx->index, frame, w, h);
}

void API_CALL on_mk_play_event_func(void *user_data, int err_code, const char *err_msg, mk_track tracks[],
                                    int track_count) {
	log_debug("on_mk_play_event_func!");
    PlayContext *user_ctx = (PlayContext *) user_data;
    if (err_code == 0) {
        //success
        log_debug("play success!");
        int i;
        for (i = 0; i < track_count; ++i) {
            if (mk_track_is_video(tracks[i])) {
                log_info("got video track: %s", mk_track_codec_name(tracks[i]));
                user_ctx->video_decoder = mk_decoder_create(tracks[i], 0);
                mk_decoder_set_cb(user_ctx->video_decoder, on_frame_decode, user_data);
                // 监听track数据回调  [AUTO-TRANSLATED:8295ebf6]
                // Listen to track data callback
                mk_track_add_delegate(tracks[i], on_track_frame_out, user_data);
            }
        }
    } else {
        log_warn("play failed: %d %s", err_code, err_msg);
    }
}

void API_CALL on_mk_shutdown_func(void *user_data, int err_code, const char *err_msg, mk_track tracks[], int track_count) {
    log_warn("play interrupted: %d %s", err_code, err_msg);
    PlayContext *user_ctx = (PlayContext *) user_data;
	void callback_shutdown_play_func_go(int);
 	return callback_shutdown_play_func_go(user_ctx->index);
}

void API_CALL init_play_context(PlayContext *user_ctx, char *url_c, int url_len, int index) {
	memset(user_ctx, 0, sizeof(PlayContext));
    memcpy(user_ctx->url, url_c, url_len);
    user_ctx->index = index;
    user_ctx->player = mk_player_create();
    user_ctx->swscale = mk_swscale_create(3, 0, 0);
    mk_player_set_on_result(user_ctx->player, on_mk_play_event_func, user_ctx);
    mk_player_set_on_shutdown(user_ctx->player, on_mk_shutdown_func, user_ctx);
}

void API_CALL close_play_context(PlayContext *user_ctx) {
	if( user_ctx ){
		if (user_ctx->player) {
			mk_player_release(user_ctx->player);
            user_ctx->player = NULL;
		}
		if (user_ctx->video_decoder) {
			mk_decoder_release(user_ctx->video_decoder, 1);
            user_ctx->video_decoder = NULL;
		}
		if (user_ctx->swscale) {
			mk_swscale_release(user_ctx->swscale);
            user_ctx->swscale = NULL;
		}
	}
}

*/
import "C"
import (
	"fmt"
	"snpack/gdo/gimage"
	"time"
	"unsafe"
)

type PlayerHandler struct {
	playContext C.PlayContext
	index       int                //索引
	waitclose   chan struct{}      //通知断开连接
	dst         chan gimage.Gimage //往下通知
}

func (p *PlayerHandler) Init(url string, dst chan gimage.Gimage, auto bool) {
	url_len := len(url)
	if url_len >= int(C.MAX_PLAY_LEN) {
		return
	}
	p.add_play_counter()

	url_c := C.CString(url)
	defer C.free(unsafe.Pointer(url_c))
	if dst != nil {
		p.dst = dst
	} else {
		if auto {
			p.dst = make(chan gimage.Gimage, gimage.Gimage_Cache)
		}
	}
	if p.waitclose == nil {
		p.waitclose = make(chan struct{}, 1)
	}
	C.init_play_context(&p.playContext, url_c, (C.int)(url_len), (C.int)(p.index))
}

func (p *PlayerHandler) Play() {
	if p.playContext.player != nil {
		C.mk_player_play(p.playContext.player, &p.playContext.url[0])
	}
}

func (p *PlayerHandler) send_waitclose() {
	if p.waitclose == nil {
		return
	}
	if len(p.waitclose) >= 1 {
		return
	}
	p.waitclose <- struct{}{}
	// fmt.Printf("send_waitclose\n")
}

func (p *PlayerHandler) Wait() {
	fmt.Printf("Wait start\n")
	//这里等待关闭
	<-p.waitclose
	p.del_play_counter()
	//通知后面的线程关闭
	if p.dst != nil {
		// close(p.dst)
		p.dst = nil
	}
	fmt.Printf("Wait end\n")
}

func (p *PlayerHandler) Close() {
	C.close_play_context(&p.playContext)
	p.send_waitclose()
}

func (p *PlayerHandler) GetChan() chan gimage.Gimage {
	return p.dst
}

func Play() {
	var playerHandler PlayerHandler
	playerHandler.Init("rtsp://user:UserQ1jjd621.@192.168.173.240:580/cam/realmonitor?channel=4&subtype=0", nil, true)
	playerHandler.Play()
	defer playerHandler.Close()
	ch := playerHandler.GetChan()
	num := 0
	go func() {
		for {
			img, ok := <-ch
			if ok {
				fmt.Printf("callback_frame_play_func_go %s\n", time.Now().Format(time.StampMilli))
				num++
				img.SaveImage(fmt.Sprintf("%d.jpg", num))
				img.Close()
			}
		}
	}()

	//等待关闭
	playerHandler.Wait()
}
