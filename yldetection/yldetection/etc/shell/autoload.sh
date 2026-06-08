#!/bin/sh

# 自动检测网卡 假设需要自己当路由器也当交换机的情况

while true ; do
    eth1_ips=$(ip addr show eth1 | grep -Eo "([0-9]{1,3}[.]){3}[0-9]{1,3}")
    eth1_one=$(echo "$eth1_ips" | head -1)
    eth1_num=$(echo "$eth1_ips" | wc -l)
    if [ "$eth1_one" = "192.168.200.1" ] && [ "${eth1_num}" -eq "2" ]; then
        # 新增 192.168.200.55的副ip
        ip addr add 192.168.200.55/24 dev eth1
        # # 新增 192.168.200.156的副ip
        # ip addr add 192.168.200.156/24 dev eth1
        # 允许eth1经过eth0上网
        iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE
        iptables -A FORWARD -i eth1 -o eth0 -j ACCEPT
        # 允许eth1经过lte0上网
        iptables -t nat -A POSTROUTING -o let0 -j MASQUERADE
        iptables -A FORWARD -i eth1 -o let0 -j ACCEPT

        iptables -A FORWARD -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT
        #break
    fi
    sleep 30
done

exit 0