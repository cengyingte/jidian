#!/bin/sh

#cp -rf include/ /opt/sophon/sophon-opencv_0.7.0

cp ./etc/shell/yldetection.service /etc/systemd/system
systemctl enable yldetection
systemctl start yldetection


# /home/xmrbi/yldetection/etc/shell
# sudo apt-get install libssl-dev libssh2-1-dev
# cp /home/xmrbi/project/Edge-SDK/build/libdj_video.so etc/bank/snpack/gdo/gvideo/videoedgsdk/lib/