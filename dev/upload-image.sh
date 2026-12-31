#!/usr/bin/env bash
set -euo pipefail
# usage: ./upload-image.sh <image-file>

resp=$(curl -q -XPOST -H 'Content-Type: application/json' "http://localhost:8080/server/v1alpha1/images" -d '{"name":"test-img","labels":{"k":"v"}}')

echo "$resp"
id=$(echo "$resp" | jq -r '.image.id')

echo "image id: $id"

curl --fail-with-body \
  -F "file=@$1;type=application/zstd" \
  "http://localhost:8080/server/v1alpha1/images/$id/upload"

curl -H 'Content-Type: application/json' -XPOST http://localhost:8080/server/v1alpha1/minigame-servers -d "{\"imageId\":\"$id\",\"name\":\"test\",\"flavorId\":\"c57e4d4c-ad5a-4767-90a9-16f818526823\"}"