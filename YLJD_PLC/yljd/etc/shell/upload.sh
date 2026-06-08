#!/bin/sh


prjName=yljd

usrPath=/opt/
uploadfile=${usrPath}${prjName}/etc/shell/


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
# gunzip $prjName.tar.gz
# tar -xvf $prjName.tar -C ${usrPath}
# rm $prjName.tar 
tar -zxvf $prjName.tar.gz -C ${usrPath}${prjName}
rm $prjName.tar.gz 

chmod -R 777 ${usrPath}
chmod -R 777 ${uploadfile}

# cp ${uploadfile}/S99app.sh /etc/init.d/
# cp ${uploadfile}/S99app.sh /etc/rcS.d/

if [ -d /data/mount_check.sh ];then
	echo "nothing to do"
elif [ -d /etc/rc.d/ ];then
	echo "-------mtk!!-------" 
	cp ${usrPath}${prjName}/etc/shell/S99app.sh /etc/rc.d/
	# if [ -f /opt/yljd/pole_node ];then
	# 	mkdir -p /opt/ylbg/etc/yw
	# 	mv /opt/yljd/pole_node /opt/ylbg/etc/yw/pole_node
	# fi
else
	# a7
	cp ${uploadfile}/S99app.sh /etc/rcS.d/
fi

date
echo "------Update success!!--------"
echo "-----Now please reboot---"

sleep 3

reboot
