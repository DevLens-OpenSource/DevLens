# DevLens development toolchain image.
# Used to build/test all Go services without requiring a host Go install.
FROM golang:1.23-bookworm

RUN apt-get update && apt-get install -y --no-install-recommends \
    git \
    ca-certificates \
    file \
    vim \
    jq \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /workspace

# Keep the container alive for interactive use.
CMD ["sleep", "infinity"]
