# Stage 1: fetch and prepare the original pyfiglet source (tools stay here)
FROM alpine:3.20 AS source

RUN apk add --no-cache git

WORKDIR /src
RUN git clone https://github.com/pwaller/pyfiglet . \
    && git checkout 255827efbc09d662875dad50fa0edc1e1263bf45 \
    && rm -rf .git \
    && rm -rf pyfiglet/fonts-contrib test-fonts \
    && mkdir -p pyfiglet/fonts \
    && cp pyfiglet/fonts-standard/* pyfiglet/fonts/

# Stage 2: agent's room (no git, no python)
FROM golang:1.23-alpine3.20

ENV CGO_ENABLED=0 \
    GOTOOLCHAIN=local

RUN apk add --no-cache bash \
    && adduser -D -u 1000 player

COPY --from=source --chown=player:player /src /workspace/repo

USER player
WORKDIR /workspace/repo
