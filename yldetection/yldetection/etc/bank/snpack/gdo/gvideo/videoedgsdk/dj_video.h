#ifndef __DJ_VIDEO_H__
#define __DJ_VIDEO_H__

#include "dj_video_call.h"

#ifdef __cplusplus

extern "C" {

#endif

//CAMERA_TYPE: 0-FPV. 1-Payload
//QUALITY: 1-540p. 2-720p. 3-720pHigh. 4-1080p. 5-1080pHigh
//SOURCE: 1-wide 2-zoom 3-IR 
// 1 5 1
int c_init_dj_video(int id, int CameraType, int StreamQuality, int CameraSource, DJVIDEOEdgSDKCallBackDataInfo callback);
int c_set_dj_video(int id, int CameraType, int StreamQuality, int CameraSource);

int c_set_dj_file_callback(int id, DJVIDEOEdgSDKCallBackDataInfo callback, int enable);
int c_set_dj_file_get(int id, char *file_path, char *outdata, int *outlen);

#ifdef __cplusplus    
}
#endif


#endif

