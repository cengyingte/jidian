#!/bin/sh


chmod 777 yldetection
cp /home/xmrbi/data/yldetection/etc/shell/yldetection.service /etc/systemd/system
systemctl enable yldetection
systemctl start yldetection
