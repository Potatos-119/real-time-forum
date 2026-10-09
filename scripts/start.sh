#!/bin/bash
# builds the image and makes the container the first time, after that it only starts it

cd "$(dirname "$0")/.." || exit 1

if [ -z "$(docker ps -aq -f name=^real-time-forum$)" ]; then
    docker build -t real-time-forum . || exit 1
    docker run -d --name real-time-forum -p 8080:8080 real-time-forum || exit 1
else
    docker start real-time-forum || exit 1
fi

echo "Forum is running on http://localhost:8080"
