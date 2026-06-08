#!/bin/sh

PRO_NAME=/opt/yljd/yljd
UP_PRO=/opt/yljd/etc/shell/upload.sh


# ulimit -u 4096
# ulimit -i 4096

while true ; do
    sleep 5
    
    #用ps获取$PRO_NAME进程数量
    NUM=`ps | grep -w ${PRO_NAME} | grep -v grep |wc -l`
    #echo $NUM
    #少于1，重启进程
    if [ "${NUM}" -lt "1" ];then
        #echo "${PRO_NAME} was killed"
        UPNUM=`ps | grep -w ${UP_PRO} | grep -v grep |wc -l`
        if [ "${UPNUM}" -lt "1" ];then
        nohup ${PRO_NAME} >/dev/null 2>&1 &
        fi
    #大于1，杀掉所有进程，重启
    elif [ "${NUM}" -gt "1" ];then
        echo "more than 1 ${PRO_NAME},killall ${PRO_NAME}"
        killall -9 $PRO_NAME
        nohup ${PRO_NAME} >/dev/null 2>&1 &
    fi

    #kill僵尸进程
    NUM_STAT=`ps | grep -w ${PRO_NAME} | grep Z |grep -v grep | wc -l`
    #echo $NUM_STAT
    if [ "${NUM_STAT}" -gt "0" ];then
         killall -9 ${PRO_NAME}
         nohup ${PRO_NAME} >/dev/null 2>&1 &
    fi

done

