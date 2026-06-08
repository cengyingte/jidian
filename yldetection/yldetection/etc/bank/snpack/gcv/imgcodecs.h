#ifndef _OPENCV3_IMGCODECS_H_
#define _OPENCV3_IMGCODECS_H_

#include <stdbool.h>

#ifdef __cplusplus
#include <opencv2/opencv.hpp>
extern "C" {
#endif

#include "core.h"

GMat Image_IMRead(const char* filename, int flags);
bool Image_IMWrite(const char* filename, GMat img);
bool Image_IMWrite_WithParams(const char* filename, GMat img, IntVector params);
struct ByteArray Image_IMEncode(const char* fileExt, GMat img);
struct ByteArray Image_IMEncode_WithParams(const char* fileExt, GMat img, IntVector params);
GMat Image_IMDecode(ByteArray buf, int flags);

#ifdef __cplusplus
}
#endif

#endif //_OPENCV3_IMGCODECS_H_
