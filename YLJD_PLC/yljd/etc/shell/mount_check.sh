#!/bin/sh

# 设置超时时间（秒）
timeout=120
# 设置轮询间隔（秒）
interval=5

# 目标挂载点目录
mount_main="/opt"
mount_bkp="/backup"

# 挂载设备
device_main="/dev/mmcblk0p1"
device_bkp="/dev/mmcblk0p2"

# 检查挂载点函数
check_mount() {

    # 检查挂载点是否挂载到第一个目录
    if grep -qs "$device_main $mount_main" /proc/mounts; then
        dir1_mounted=1
    else
        dir1_mounted=0
    fi

    # 检查挂载点是否挂载到第二个目录
    if grep -qs "$device_bkp $mount_bkp" /proc/mounts; then
        dir2_mounted=1
    else
        dir2_mounted=0
    fi

    # 检查挂载点是否同时挂载到两个目录
    if [ "$dir1_mounted" -eq 1 ] && [ "$dir2_mounted" -eq 1 ]; then
        echo "eMMC已成功挂载到 $mount_main 和 $mount_bkp 目录" >/dev/kmsg
        # 在此处执行你想要的操作
        # 例如：
        # /path/to/your-operation.sh
        return 0 # 挂载成功，返回0
    else
        echo "eMMC未成功挂载到 $mount_main 和 $mount_bkp 目录"
        return 1 # 挂载失败，返回非0
    fi
}

# 开始时间
start_time=$(date +%s)

# 循环检测挂载点
while true; do

    check_mount
    result=$?

    if [ $result -eq 0 ]; then
        /opt/ylbg/etc/shell/deam.sh &
        /opt/yljd/etc/shell/deam.sh &
        slee 2
        exit 0 # 挂载成功，退出脚本
    fi

    # 检查超时
    current_time=$(date +%s)
    elapsed_time=$((current_time - start_time))
    if [ $elapsed_time -ge $timeout ]; then
        echo "eMMC挂载超时：挂载点未成功挂载到 $mount_main 和 $mount_bkp 目录" >/dev/kmsg
        reboot
        exit 0 # 超时退出脚本
    fi

    # 等待一段时间后继续轮询
    sleep $interval
done