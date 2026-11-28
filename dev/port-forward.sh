#!/usr/bin/env bash

docker run -it --rm --name nodeport-fwd --network kind -p $1:$1  \
  alpine/socat tcp-listen:$1,fork,reuseaddr tcp-connect:control-plane-test-control-plane:$1