FROM ubuntu:24.04@sha256:562111b88caa79c71391c0c4d3c2114a7d5c35915c20561fd893cb1e07929e6b
RUN apt-get update \
 && apt-get install -y --no-install-recommends curl ca-certificates git \
 && rm -rf /var/lib/apt/lists/*
ENV HELM_UNITTEST_TOOLS=/opt/helm-unittest/tools
# Docker caches the tools until run.sh changes.
COPY run.sh /opt/helm-unittest/install/run.sh
RUN /opt/helm-unittest/install/run.sh --install-only \
 && chmod -R a+rX /opt/helm-unittest/tools
