#!/bin/bash
# restart the SPIP viz server (usage: tools/viz.sh [stop])
cd "$(dirname "$0")/.." || exit 1
pkill -f "viz_server.py" 2>/dev/null
[ "$1" = "stop" ] && exit 0
nohup python3 tools/viz_server.py > /tmp/viz.log 2>&1 &
sleep 1
curl -s -o /dev/null -w "SPIP viz → http://localhost:8777 (status %{http_code})\n" localhost:8777/
