#!/bin/sh

PRO_NAME=/opt/yljd/yljd
UP_PRO=/opt/yljd/etc/shell/upload.sh

detectioncnt=0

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
            echo "$(date +'%Y-%m-%d %H:%M:%S') ${PRO_NAME} start" >> /opt/reload.txt
            ${PRO_NAME} >/dev/null 2>&1 &
        fi
    #大于1，杀掉所有进程，重启
    elif [ "${NUM}" -gt "1" ];then
        detectioncnt=$(( $detectioncnt + 1 ))
        echo "$(date +'%Y-%m-%d %H:%M:%S') more than ${NUM} ${detectioncnt}++ ${PRO_NAME}" >> /opt/reload.txt
        if [ "${detectioncnt}" -gt "3" ];then
        echo "$(date +'%Y-%m-%d %H:%M:%S') more than ${NUM} ${PRO_NAME},killall ${PRO_NAME}" >> /opt/reload.txt
            killall -9 $PRO_NAME
            ${PRO_NAME} >/dev/null 2>&1 &
            detectioncnt=0
        fi
    else
        detectioncnt=0
    fi

    #kill僵尸进程
    NUM_STAT=`ps | grep -w ${PRO_NAME} | grep Z |grep -v grep | wc -l`
    #echo $NUM_STAT
    if [ "${NUM_STAT}" -gt "0" ];then
         echo "$(date +'%Y-%m-%d %H:%M:%S') is Z ${PRO_NAME},killall ${PRO_NAME}" >> /opt/reload.txt
         killall -9 ${PRO_NAME}
         ${PRO_NAME} >/dev/null 2>&1 &
    fi

done