#!/bin/sh
# 开机自启 javboss 套件。
# /etc 在 QNAP 上是重启即还原的 tmpfs，官方开机钩子是持久分区
# /tmp/config/autorun.sh（init_nas.sh 检测并执行）。本脚本放那里。
APP=/share/Web/javboss
i=0
while [ ! -d "$APP" ] && [ "$i" -lt 300 ]; do
    sleep 2
    i=$((i + 1))
done
[ -d "$APP" ] && sh "$APP/javboss-suite.sh" start