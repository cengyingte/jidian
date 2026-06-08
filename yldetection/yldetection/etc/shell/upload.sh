#!/bin/sh

prjName=yldetection

installPath=/home/xmrbi/data/
usrPath=${installPath}${prjName}/
uploadfile=${usrPath}etc/shell/
backfile=${installPath}back_${prjName}/
libfile=${usrPath}etc/lib/

# echo "systemctl stop ${prjName}"
# systemctl stop ${prjName}

# echo "ps -ef|grep ${usrPath}${prjName} |grep -v grep|awk '{print \$2}'"
# exe_pid=$(ps -ef|grep ${usrPath}${prjName} |grep -v grep|awk '{print $2}')
# if [ ! -z "$exe_pid" ]; then
#   echo "kill -9 ${exe_pid}"
#   kill -9 ${exe_pid}
# fi 

# echo "ps -ef|grep ${uploadfile}deamon.sh |grep -v grep|awk '{print \$2}'"
# deamon_pid=$(ps -ef|grep ${uploadfile}deamon.sh |grep -v grep|awk '{print $2}')
# if [ ! -z "$deamon_pid" ]; then
#   echo "kill -9 ${deamon_pid}"
#   kill -9 ${deamon_pid}
# fi 

if [ ! -d "${backfile}" ]; then
  echo "mkdir -p ${backfile}"
  mkdir -p ${backfile}
fi

echo "cp -rf ${usrPath}* ${backfile}"
cp -rf ${usrPath}* ${backfile}

echo "rm -rf ${usrPath}${prjName}"
rm -rf ${usrPath}${prjName}

if [ ! -f "${prjName}.tar.gz" ]; then
  echo "tar -zxvf $uploadfile$prjName.tar.gz -C $installPath"
  tar -zxvf $uploadfile$prjName.tar.gz -C $installPath
else
  echo "tar -zxvf ${prjName}.tar.gz -C $installPath"
  tar -zxvf ${prjName}.tar.gz -C $installPath
fi

echo "chmod 777 $usrPath/*"
chmod 777 $usrPath/*

echo "777 $uploadfile*"
chmod 777 $uploadfile*

echo "cp -rf ${libfile}* /usr/local/lib"
cp -rf ${libfile}* /usr/local/lib


# 如果不是在docker下启动
# cp $uploadfile/rc.local /etc/

echo "rm -rf $uploadfile$prjName.tar.gz"
rm -rf $uploadfile$prjName.tar.gz

# 考回备份的数据库
echo "cp -rf ${backfile}conf/* ${usrPath}conf/"
cp -rf ${backfile}conf/* ${usrPath}conf/

echo "cp -rf ${backfile}etc/*.db ${usrPath}etc/"
cp -rf ${backfile}etc/*.db ${usrPath}etc/

echo "${uploadfile}upmat.sh"
${uploadfile}upmat.sh

echo "sync"
sync

date
echo "------Update success!!--------"
echo "-----Now please reboot---"

echo "ps -ef|grep ${usrPath}${prjName} |grep -v grep|awk '{print \$2}'"
exe_pid=$(ps -ef|grep ${usrPath}${prjName} |grep -v grep|awk '{print $2}')
if [ ! -z "$exe_pid" ]; then
  echo "kill -9 ${exe_pid}"
  kill -9 ${exe_pid}
fi 

reboot


