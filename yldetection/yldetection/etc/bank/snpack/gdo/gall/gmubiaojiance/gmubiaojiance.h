#ifndef __GGMUBIAOJIANCE_H__
#define __GGMUBIAOJIANCE_H__

#include "../../../gcv/core.h"

typedef struct
{
    // void *ptr;
    int index;
} gmubiaojiance_s;

#ifdef __cplusplus

extern "C" {

#endif

gmubiaojiance_s *c_gmubiaojiance_New(char *detPath, int use_tracker);
void c_gmubiaojiance_Close(gmubiaojiance_s *l);

int c_gmubiaojiance_Detect(gmubiaojiance_s *l, void* srcImg, int cameraId, int deivceId, int w, int h, char *outdata, int *outlen, int maxlen, int slice);


#ifdef __cplusplus    
}
#endif


#endif