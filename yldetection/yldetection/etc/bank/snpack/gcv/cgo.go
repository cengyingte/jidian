//go:build !customenv
// +build !customenv

package gcv

// Changes here should be mirrored in contrib/cgo.go and cuda/cgo.go.

/*
#cgo !windows pkg-config: opencv4
#cgo CXXFLAGS:   --std=c++14
#cgo windows pkg-config: opencv4 libavformat libswscale libavfilter libavdevice libavcodec libswresample libavutil
#cgo windows  CPPFLAGS:   -I /opt/sophon/libsophon-0.4.9/include
#cgo windows  LDFLAGS:    -L /opt/sophon/sophon-opencv_0.7.0/lib/ -lavcodec -lavformat -lavutil -lbz2 -lcrypto -lopencv_calib3d -lopencv_core -lopencv_dnn -lopencv_features2d  -lopencv_flann -lopencv_gapi -lopencv_highgui -lopencv_imgcodecs -lopencv_imgproc -lopencv_ml -lopencv_objdetect -lopencv_photo -lopencv_stitching -lopencv_videoio -lopencv_video -lssl -lswresample -lswscale -lvpx -lpthread
#cgo windows  CPPFLAGS:   -IC:/opencv/build/install/include
#cgo windows  LDFLAGS:    -LC:/opencv/build/install/x64/mingw/lib -lopencv_core430 -lopencv_face430 -lopencv_videoio430 -lopencv_imgproc430 -lopencv_highgui430 -lopencv_imgcodecs430 -lopencv_objdetect430 -lopencv_features2d430 -lopencv_video430 -lopencv_dnn430 -lopencv_xfeatures2d430 -lopencv_plot430 -lopencv_tracking430 -lopencv_img_hash430 -lopencv_calib3d430
*/
import "C"
