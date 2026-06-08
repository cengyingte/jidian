#!/bin/sh

# sleep 20

# /home/xmrbi/data/yldetection/etc/shell/wireinit.sh

# sleep 10

getTimeCurrent(){
    time=$(date +%s)
    return $time
}

getTimeInterval() {
    start=$1
    end=$2
    time=$(( $end - $start ))
    return $time
}

ec20_exit=`lsusb | grep 2c7c:0125 |wc -l`

PRO_NAME=/home/xmrbi/data/yldetection/yldetection
UP_PRO=/home/xmrbi/data/yldetection/etc/shell/upload.sh
PRO_BACK=/home/xmrbi/data/yldetection/etc/back/yldetection
BACK_PATH=/home/xmrbi/data/yldetection/etc/back

#重启的次数
restart_num=0
getTimeCurrent
last_restart_time=$?
enable_gps=0

while true ; do
     #用ps获取$PRO_NAME进程数量
     NUM=`ps -aux | grep -w ${PRO_NAME} | grep -v grep |wc -l`
     #echo $NUM
     #少于1，重启进程
     if [ "${NUM}" -lt "1" ];then
         #echo "${PRO_NAME} was killed"
         UPNUM=`ps -aux | grep -w ${UP_PRO} | grep -v grep |wc -l`
         if [ "${UPNUM}" -lt "1" ];then
          nohup ${PRO_NAME} >/dev/null 2>&1 &

          getTimeCurrent
          current=$?
          getTimeInterval $last_restart_time $current
          interval=$?
          if [ "${interval}" -lt "10" ];then
            restart_num=$(( $restart_num + 1 ))
          else
            restart_num=0
          fi
          last_restart_time=$current

         fi
     #大于1，杀掉所有进程，重启
     elif [ "${NUM}" -gt "1" ];then
        echo "more than 1 ${PRO_NAME},killall ${PRO_NAME}"
        killall -9 $PRO_NAME
        nohup ${PRO_NAME} >/dev/null 2>&1 &
     fi
     #kill僵尸进程
     NUM_STAT=`ps -aux | grep -w ${PRO_NAME} | grep Z |grep -v grep | wc -l`
     #echo $NUM_STAT
    if [ "${NUM_STAT}" -gt "0" ];then
         killall -9 ${PRO_NAME}
         nohup ${PRO_NAME} >/dev/null 2>&1 &
    fi

    if [ "${restart_num}" -gt "5" ];then
        echo "restart_num $restart_num is more than 5 , copy back to run"
        restart_num=0
        # cp $PRO_BACK $PRO_NAME
        # chmod 777 $PRO_NAME
        # cp ${BACK_PATH}/*.so /lib/
        # cp ${BACK_PATH}/*.onnx /home/xmrbi/data/yldetection/etc/model
        # cp ${BACK_PATH}/*.trtmodel /home/xmrbi/data/yldetection/etc/model
    fi

    if [ "${ec20_exit}" -eq "1" ];then
        if [ "${enable_gps}" -lt "10" ];then
            ((enable_gps++))
            echo xmrbi |sudo -S mmcli -m 0 --location-enable-gps-nmea
        fi
    fi
    sleep 5s

done


exit 0

