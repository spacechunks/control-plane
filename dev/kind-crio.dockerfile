# from https://github.com/cri-o/cri-o/blob/main/tutorials/crio-in-kind.md
ARG KINDEST_NODE_IMAGE=kindest/node:v1.36.1
FROM ${KINDEST_NODE_IMAGE}

ARG CRIO_VERSION
ARG PROJECT_PATH=prerelease:/$CRIO_VERSION

RUN echo "Installing packages ..." \
&& apt-get clean \
&& apt-get update -y \
&& DEBIAN_FRONTEND=noninteractive apt-get install -y \
curl ca-certificates gnupg \
&& echo "Installing cri-o ..." \
&& mkdir -p /etc/apt/keyrings \
&& curl -fsSL https://download.opensuse.org/repositories/isv:/cri-o:/$PROJECT_PATH/deb/Release.key | gpg --dearmor -o /etc/apt/keyrings/cri-o-apt-keyring.gpg \
&& echo "deb [signed-by=/etc/apt/keyrings/cri-o-apt-keyring.gpg] https://download.opensuse.org/repositories/isv:/cri-o:/$PROJECT_PATH/deb/ /" | tee /etc/apt/sources.list.d/cri-o.list \
&& apt-get update \
&& DEBIAN_FRONTEND=noninteractive apt-get --option=Dpkg::Options::=--force-confdef install -y cri-o podman \
&& sed -i 's/containerd/crio/g' /etc/crictl.yaml \
&& systemctl disable containerd \
&& systemctl enable crio

# the dev registry started by docker-compose only serves plain HTTP, so trust
# it as an insecure registry instead of letting crio default to HTTPS.
RUN mkdir -p /etc/containers/registries.conf.d \
&& printf '[[registry]]\nlocation = "registry:5000"\ninsecure = true\n' \
    > /etc/containers/registries.conf.d/dev-registry.conf
