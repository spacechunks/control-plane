#!/bin/bash
# from https://github.com/cri-o/cri-o/blob/main/tutorials/crio-in-kind.md.
set -euo pipefail

CRIO_VERSION=$1
TARGET="kindnode/crio:$1"

if docker image inspect "$TARGET" >/dev/null 2>&1; then
  echo "image already exists"
  exit 0
fi

cd "$(dirname "${BASH_SOURCE[0]}")"

case "$(uname -m)" in
  arm64|aarch64) PLATFORM=linux/arm64 ;;
  x86_64) PLATFORM=linux/amd64 ;;
  *) echo "unsupported host architecture: $(uname -m)" >&2; exit 1 ;;
esac

echo "Building intermediate image ${TARGET}-tmp ..."
docker build --build-arg CRIO_VERSION="$CRIO_VERSION" -t "${TARGET}-tmp" -f kind-crio.dockerfile .

echo "Building final image $TARGET ..."
docker run --privileged --rm -d --name crio-builder --entrypoint sleep "${TARGET}-tmp" infinity

function cleanup {
  docker kill crio-builder >/dev/null 2>&1 || true
}
trap cleanup EXIT

# Start crio & containerd daemons so we can migrate images between them.
docker exec -d crio-builder containerd
docker exec -d crio-builder crio
sleep 3

# Migrate the pinned kube-* images from containerd to CRI-O's storage.
docker exec crio-builder bash -c "
  for IMG in \$(ctr -n k8s.io images list -q | grep 'registry.k8s.io/kube-'); do
    echo \"Migrating \$IMG ...\"
    ctr -n k8s.io image export --platform '${PLATFORM}' - \"\$IMG\" | podman load
  done
"

# Commit the final image, restoring the original entrypoint.
docker commit --change 'ENTRYPOINT [ "/usr/local/bin/entrypoint", "/sbin/init" ]' crio-builder "$TARGET"

echo "Finished building image: $TARGET"
