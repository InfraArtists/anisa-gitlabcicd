#!/bin/bash

while true; do
    echo "This is an infinite loop. Press Ctrl+C to stop."
    sleep 1
    status=$(curl -s -o /dev/null -w "%{http_code}" http://irib.ir)
    if [ "$status" -eq 200 ]; then
        echo "Irib is up!"
    else
        echo "Irib is down! Status code: $status"
    fi
done
