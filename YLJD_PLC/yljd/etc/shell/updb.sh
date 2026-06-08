#!/bin/sh


prjName=yljd

usrPath=/opt/${prjName}/
uploadfile=${usrPath}/etc/shell/

# kill -9 $(pidof /opt/${prjName}/etc/shell/deam.sh)
# kill -9 $(pidof ${prjName})

rede_pid=$(ps |grep /opt/yljd/etc/shell/deam.sh|grep -v grep|awk '{print $1}')
if [ -n "${rede_pid}" ]; then
	echo "kill ${rede_pid}"
	kill "${rede_pid}"
fi
workpid=$(ps |grep "/opt/yljd/yljd" |grep -v grep|awk '{print $1}')
if [ -n "${workpid}" ]; then
	echo "kill ${workpid}"
	kill "${workpid}"
fi

cd $uploadfile 

cp init.db /opt/${prjName}/etc

date
echo "------Update success!!--------"
echo "-----Now please reboot---"

sleep 3

reboot
