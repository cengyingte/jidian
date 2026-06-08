#ifndef __USER_ORIN_VIDEO_H__
#define __USER_ORIN_VIDEO_H__

// #include "dj_video_call.h"


typedef void* UserOrinVideoSource;
typedef void* UserOrinVideoOutput;
typedef void* UserOrinFont;

#ifdef __cplusplus

extern "C" {

#endif

//视频获取
UserOrinVideoSource c_UserOrinVideoSource_New( char * url , int device);
void c_UserOrinVideoSource_Close(UserOrinVideoSource v);
int c_UserOrinVideoSource_GetWidth(UserOrinVideoSource v);
int c_UserOrinVideoSource_GetHeight(UserOrinVideoSource v);
int c_UserOrinVideoSource_Capture(UserOrinVideoSource v, void** image);

//视频输出,图片输出
UserOrinVideoOutput c_UserOrinVideoOutput_New( char * url , int device);
void c_UserOrinVideoOutput_Close(UserOrinVideoOutput v);
int c_UserOrinVideoOutput_Render(UserOrinVideoOutput v, void* image, int width, int height);
int c_UserOrinVideoOutput_IsStreaming(UserOrinVideoOutput v);

//拷贝相关
void c_f1(void** gpu_ptr, int count, int device);
void c_releaseDeviceMemory(void* gpu_ptr);
void c_f2(void* gpu_src, void* gpu_dst, int count);
void c_f3(void* gpu_src, void* cpu_dst, int count);
void c_f2_RGB8ToBGR8(void* gpu_src, void* gpu_dst, int width, int height);
void c_f3_RGB8ToBGR8(void* gpu_src, void* cpu_dst, int width, int height);

//绘制
void c_cudaDrawRect(void* gpu_src, int width, int height, int left, int top, int right, int bottom, char r, char g, char b, char a);
UserOrinFont c_UserOrinFont_New( char* font, float size);
int c_cudaDrawFont(UserOrinFont v, void* gpu_src, int width, int height, char* str, int x, int y);

#ifdef __cplusplus    
}
#endif


#endif

