#!/bin/sh


# 预留的执行




# chmod 777 /home/xmrbi/yldetection/etc/model/*
# chmod 777 /home/xmrbi/yldetection/etc/shell/*

# cp /home/xmrbi/yldetection/etc/lib/*.so /usr/local/lib/

# echo "===========================" >> /home/xmrbi/yldetection/etc/upload.log
# echo "upload at" >> /home/xmrbi/yldetection/etc/upload.log
# date >> /home/xmrbi/yldetection/etc/upload.log



# ec20_exit=`lsusb | grep 2c7c:0125 |wc -l`
# if [ "${ec20_exit}" -lt "1" ];then
#     #设置4g模块频道
#     echo -en "AT+CNBP=0x0002000004400180,0x000001E000000000,0x000000000000003F\r\n" > /dev/ttyUSB2
#     echo -en "AT+CNMP=2\r\n" > /dev/ttyUSB2
#     echo -en "ATE0\r\n" > /dev/ttyUSB2
#     echo -en "AT+DIALMODE=0\r\n" > /dev/ttyUSB2
#     echo -en "AT\$MYCONFIG="usbnetmode",0\r\n" > /dev/ttyUSB2
#     echo -en "AT+CUSBPIDSWITCH=9011,1,1\r\n" > /dev/ttyUSB2
#     echo -en "AT+CNBP=0x0002000004400180,0x000001E000000000,0x000000000000003F\r\n" > /dev/ttyUSB3
#     echo -en "AT+CNMP=2\r\n" > /dev/ttyUSB3
#     echo -en "ATE0\r\n" > /dev/ttyUSB3
#     echo -en "AT+DIALMODE=0\r\n" > /dev/ttyUSB3
#     echo -en "AT\$MYCONFIG="usbnetmode",0\r\n" > /dev/ttyUSB3
#     echo -en "AT+CUSBPIDSWITCH=9011,1,1\r\n" > /dev/ttyUSB3
#     #sudo nmcli connection modify "Mobile_Internet" connection.autoconnect no
#     killall ModemManager
#     systemctl disable ModemManager.service
# else
#         systemctl enable ModemManager.service
#         echo 'ec20不需要设置'
# fi

# nmcli device wifi hotspot ifname wlan0 con-name ylHostspot ssid yl_dljc_h password 12345678
# nmcli connection modify ylHostspot connection.autoconnect yes

echo "------Upmat success!!--------"