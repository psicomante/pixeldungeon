#!/bin/sh
# Shattered Pixel Dungeon port for Miyoo Mini / Mini Plus.
# Save data and rankings are kept in this directory.
cd "$(dirname "$0")" || exit 1
sz=$( { wc -c < pixeldungeon.log; } 2>/dev/null); [ $((${sz:-0})) -gt 65536 ] && mv -f pixeldungeon.log pixeldungeon.log.old
CPUMIN=/sys/devices/system/cpu/cpu0/cpufreq/scaling_min_freq
[ -s /tmp/minideck-cpumin ] || cat $CPUMIN > /tmp/minideck-cpumin 2>/dev/null
oldmin=$(cat /tmp/minideck-cpumin 2>/dev/null)
[ -n "$oldmin" ] && [ "$oldmin" -lt 1000000 ] && echo 1000000 > $CPUMIN 2>/dev/null
restore() { [ -n "$oldmin" ] && echo "$oldmin" > $CPUMIN 2>/dev/null; }
trap 'restore; exit 0' TERM HUP INT
./pixeldungeon 2>> pixeldungeon.log
restore
