#!/bin/sh

echo xmrbi |sudo -S nmcli connection up mobile --ask
sleep 1
echo xmrbi |sudo -S mmcli -m 0 --location-enable-gps-nmea
