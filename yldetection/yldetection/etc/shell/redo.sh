#!/bin/sh


while true ; do

    cp /home/xmrbi/data/yldetection/etc/init.db.noup /home/xmrbi/data/yldetection/etc/init.db

    systemctl stop yldetection
    sleep 5
    systemctl start yldetection

    sleep 300
done



#!/bin/sh

while true ; do
    rm /data/ftp/*

    sleep 3600
done


#!/bin/sh

while true ; do
    sleep 86400
    reboot
done