################################################################################
# Flutter SDK 3.32.0 — pinned builder base image.
#
# Used by dev/embassy/Dockerfile.node (panel build). Built once; see README:
#   docker build -t embassy/flutter-builder:3.32.0 dev/builders/flutter
################################################################################

FROM ubuntu:20.04 AS flutter-builder

ENV DEBIAN_FRONTEND=noninteractive

# ------------------------------------------------------------------------------
# System packages
# ------------------------------------------------------------------------------
USER root

RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    git \
    unzip \
    xz-utils \
    zip \
    cmake \
    clang \
    ninja-build \
    pkg-config \
    libglu1-mesa \
    openjdk-8-jdk \
    wget \
    libgconf-2-4 \
    gdb \
    libstdc++6 \
    fonts-droid-fallback \
    python3 \
    ca-certificates \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# ------------------------------------------------------------------------------
# Non-root user
# ------------------------------------------------------------------------------
RUN useradd -ms /bin/bash developer

USER developer
WORKDIR /home/developer

# ------------------------------------------------------------------------------
# Flutter variables
# ------------------------------------------------------------------------------
ARG FLUTTER_VERSION=3.32.0

ENV FLUTTER_SDK=/home/developer/flutter \
    PATH="/home/developer/flutter/bin:/home/developer/flutter/bin/cache/dart-sdk/bin:${PATH}" \
    FLUTTER_ALLOW_ROOT=0

# ------------------------------------------------------------------------------
# Clone Flutter SDK and pin exact version
#
# IMPORTANT:
# Do NOT run "flutter channel stable" after this.
# It can move the SDK away from the pinned tag.
# ------------------------------------------------------------------------------
RUN git clone https://github.com/flutter/flutter.git "${FLUTTER_SDK}" \
    && cd "${FLUTTER_SDK}" \
    && git fetch --tags \
    && git checkout "tags/${FLUTTER_VERSION}"

# ------------------------------------------------------------------------------
# Git safe directory
# ------------------------------------------------------------------------------
RUN git config --global --add safe.directory "${FLUTTER_SDK}"

# ------------------------------------------------------------------------------
# Flutter setup
# ------------------------------------------------------------------------------
RUN flutter --version \
    && flutter --version | grep "Flutter ${FLUTTER_VERSION}" \
    && flutter config --enable-web \
    && flutter doctor -v

CMD ["bash"]
