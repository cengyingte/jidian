#!/bin/sh


ec20_exit=`lsusb | grep 2c7c:0125 |wc -l`
if [ "${ec20_exit}" -lt "1" ];then
    #sudo dhclient -v usb1 &
    #echo 'nameserver 114.114.114.114' > /etc/resolv.conf
    #设置4g模块频道
    echo -en "AT+CNBP=0x0002000004400180,0x000001E000000000,0x000000000000003F\r\n" > /dev/ttyUSB2
    echo -en "AT+CNMP=2\r\n" > /dev/ttyUSB2
    echo -en "ATE0\r\n" > /dev/ttyUSB2
    echo -en "AT+CNBP=0x0002000004400180,0x000001E000000000,0x000000000000003F\r\n" > /dev/ttyUSB3
    echo -en "AT+CNMP=2\r\n" > /dev/ttyUSB3
    echo -en "ATE0\r\n" > /dev/ttyUSB3
    echo 'sim7600需要代码'
else
    sleep 15
    echo 'ec20不需要设置'
    echo xmrbi |sudo -S nmcli connection modify mobile ipv4.route-metric 99
    echo xmrbi |sudo -S nmcli connection up mobile --ask
    sleep 10
    echo xmrbi |sudo -S mmcli -m 0 --location-enable-gps-nmea
    echo -en "AT+QGPS=1\r\n" > /dev/ttyUSB2
    echo -en "AT+QGPS=1\r\n" > /dev/ttyUSB3
fi


iptables -R FORWARD 1 -i wlan0  -m state --state ESTABLISHED,RELATED -j DROP

