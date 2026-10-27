# Langflow sandbox image for cmd/foreignrunner's `langflow` runtime.
#
# It holds the real Langflow executor (lfx) and its dependencies, installed from a
# hash-locked requirements file, and NOTHING else: the script that runs a component
# is passed to `python -c` by the runner (foreignrunner/langflow_bootstrap.go), and
# the component's code arrives on stdin. The sandbox it runs in has no network, a
# read-only root, no mounts and no capabilities; this image only has to hold the
# interpreter and the packages.
#
# Build:   dev/build-lfx-runner.sh            (local tag, development)
# Publish: .github/workflows/lfx-runner.yml   (GHCR, by digest — production)
# Update:  dev/build-lfx-runner.sh --lock     (re-resolve requirements.lock)
FROM python:3.13-slim@sha256:b3575dcf816cdacc5292df77a6e3e59b8941631078373a045efa2ac1e9c5c3b2

ENV PIP_DISABLE_PIP_VERSION_CHECK=1 \
    PIP_NO_CACHE_DIR=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    DO_NOT_TRACK=true

COPY requirements.lock /tmp/requirements.lock
# --require-hashes: every package, including transitive ones, must match a hash in
# the lock; a tampered or swapped upload fails the build.
RUN pip install --require-hashes -r /tmp/requirements.lock \
    && rm /tmp/requirements.lock \
    && groupadd -g 10001 sandbox && useradd -u 10001 -g 10001 -m -d /home/sandbox -s /usr/sbin/nologin sandbox

USER 10001:10001
WORKDIR /home/sandbox
