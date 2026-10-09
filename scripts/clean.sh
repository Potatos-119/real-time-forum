#!/bin/bash
# removes the container and the image, the database inside is deleted too

docker rm -f real-time-forum
docker rmi real-time-forum
