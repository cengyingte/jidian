#!/bin/sh

PRO_NAME=/opt/ylbg/etc/yw/pole_node





while true ; do
    sleep 10
    
    #用ps获取$PRO_NAME进程数量
    NUM=`ps | grep -w ${PRO_NAME} | grep -v grep |awk 'END{print NR}'`
    #echo $NUM
    #少于1，重启进程
    if [ "${NUM}" -lt "1" ];then
        #echo "${PRO_NAME} was killed"
        ${PRO_NAME} >/dev/null 2>&1 &
    #大于1，杀掉所有进程，重启
    elif [ "${NUM}" -gt "1" ];then
        echo "more than 1 ${PRO_NAME},killall ${PRO_NAME}"
        killall -9 $PRO_NAME
        ${PRO_NAME} >/dev/null 2>&1 &
    fi

    #kill僵尸进程
    NUM_STAT=`ps | grep -w ${PRO_NAME} | grep Z |grep -v grep | awk 'END{print NR}'`
    #echo $NUM_STAT
    if [ "${NUM_STAT}" -gt "0" ];then
         killall -9 ${PRO_NAME}
         ${PRO_NAME} >/dev/null 2>&1 &
    fi

done

