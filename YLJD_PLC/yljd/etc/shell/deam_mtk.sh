#!/bin/sh

PRO_NAME=/opt/yljd/yljd
UP_PRO=/opt/yljd/etc/shell/upload.sh


while true ; do
    sleep 5
    
    #用ps获取$PRO_NAME进程数量
    NUM=`ps | grep -w ${PRO_NAME} | grep -v grep |awk 'END{print NR}'`
    #echo $NUM
    #少于1，重启进程
    if [ "${NUM}" -lt "1" ];then
        #echo "${PRO_NAME} was killed"
        UPNUM=`ps | grep -w ${UP_PRO} | grep -v grep |awk 'END{print NR}'`
        if [ "${UPNUM}" -lt "1" ];then
            ${PRO_NAME} >/dev/null 2>&1 &
        fi
    fi

    #kill僵尸进程
    NUM_STAT=`ps | grep -w ${PRO_NAME} | grep Z |grep -v grep | awk 'END{print NR}'`
    #echo $NUM_STAT
    if [ "${NUM_STAT}" -gt "0" ];then
         killall -9 ${PRO_NAME}
         ${PRO_NAME} >/dev/null 2>&1 &
    fi

done

