#!/bin/sh
# QNAP 服务封装：javboss + caddy 一起起停，内置 watchdog 崩溃自愈。
# 部署位置：/etc/init.d/javboss-suite（开机由 /etc/init.d/rcS 经
# /etc/rcS_init.d/S99javboss 符号链接调用 start）。
APP=/share/Web/javboss
WATCHDOG_LOG=$APP/logs/javboss-watchdog.log

alive() {
    # 排除 watchdog 自身：其 cmdline 含 "$APP/javboss-suite.sh"，会被
    # "$APP/javboss" 前缀匹配误判为存活
    ps | grep -v grep | grep -v "javboss-suite" | grep -q "$1"
}

watchdog_loop() {
    while true; do
        sleep 30
        alive "$APP/javboss" || {
            echo "$(date) watchdog: javboss down, restarting" >> "$WATCHDOG_LOG"
            # kill -9 残留的 -wal/-shm 会让下次启动报 enable WAL 错误，先清掉
            rm -f "$APP/data/javboss.db-wal" "$APP/data/javboss.db-shm"
            "$APP/javboss" >> "$APP/javboss.log" 2>&1 </dev/null &
        }
        alive "$APP/caddy run" || {
            echo "$(date) watchdog: caddy down, restarting" >> "$WATCHDOG_LOG"
            XDG_DATA_HOME="$APP/caddy-data" "$APP/caddy" run --config "$APP/Caddyfile" >> "$APP/caddy.log" 2>&1 </dev/null &
        }
    done
}

case "$1" in
start)
    cd "$APP" || exit 1
    if alive "$APP/javboss"; then
        echo javboss-alive
    else
        "$APP/javboss" >> "$APP/javboss.log" 2>&1 </dev/null &
    fi
    if alive "$APP/caddy run"; then
        echo caddy-alive
    else
        XDG_DATA_HOME="$APP/caddy-data" "$APP/caddy" run --config "$APP/Caddyfile" >> "$APP/caddy.log" 2>&1 </dev/null &
    fi
    if ps | grep "javboss-suite.*watchdog" | grep -v grep >/dev/null 2>&1; then
        echo watchdog-alive
    else
        sh "$0" watchdog >> "$WATCHDOG_LOG" 2>&1 </dev/null &
    fi
    ;;
watchdog)
    watchdog_loop
    ;;
stop)
    for p in $(ps | grep "javboss-suite.*watchdog" | grep -v grep | awk '{print $1}'); do kill $p; done
    for p in $(ps | grep "$APP/javboss" | grep -v grep | awk '{print $1}'); do kill $p; done
    for p in $(ps | grep "$APP/caddy run" | grep -v grep | awk '{print $1}'); do kill $p; done
    ;;
esac
