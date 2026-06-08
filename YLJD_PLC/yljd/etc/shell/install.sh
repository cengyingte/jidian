#!/bin/sh

tftpSerIP=''
usrPath=/opt/
prjName=yljd

if [ ! -f $prjName.tar.gz ];then
  echo "文件不存在,往服务端取"
  while true
	do  
		echo -n "Please Input tftp server IP Address:"
		read tftpSerIP
		##echo $tftpSerIP
		cd $usrPath
		tftp -gr $prjName.tar.gz $tftpSerIP      
		if [ $? -eq 0 ]; then 
			echo "tftp transmission OK"
			break
		else
			echo "tftp transmission failed! Please check and try it once more!"
			echo ""
		fi
	done
fi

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

if [ ! -d ${usrPath}${prjName} ];then
	mkdir -p ${usrPath}${prjName}
fi

# gunzip $prjName.tar.gz
# tar -xvf $prjName.tar -C ${usrPath}${prjName}
# rm $prjName.tar 
tar -zxvf $prjName.tar.gz -C ${usrPath}${prjName}
rm $prjName.tar.gz 

chmod -R 777 ${usrPath}${prjName}/etc/shell/
# sig
# cp ${usrPath}${prjName}/etc/shell/S99app.sh /etc/init.d/
if [ -f /data/mount_check.sh ];then
	echo "-------ec200!!-------" 
	cp ${usrPath}${prjName}/etc/shell/mount_check.sh /data/mount_check.sh
elif [ -d /etc/rc.d/ ];then
	echo "-------mtk!!-------" 
	cp ${usrPath}${prjName}/etc/shell/S99app.sh /etc/rc.d/
	# if [ -f /opt/yljd/pole_node ];then
	# 	mkdir -p /opt/ylbg/etc/yw
	# 	mv /opt/yljd/pole_node /opt/ylbg/etc/yw/pole_node
	# fi
else
	# a7
	echo "-------a7!!-------" 
	cp ${usrPath}${prjName}/etc/shell/S99app.sh /etc/rcS.d/
fi

rm -rf /opt/tmp
rm -rf /opt/park
rm -rf /opt/update.sh
#rm /etc/init.d/S91park

echo "-------Update success!!-------" 
echo "-------Please reboot!!-------" 
