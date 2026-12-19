FROM --platform=$BUILDPLATFORM node:26-alpine AS front-builder
WORKDIR /app/frontend
COPY sub/material /app/sub/material
COPY frontend/ ./
RUN npm ci && npm run build

FROM golang:1.27-alpine AS backend-builder
WORKDIR /app
ARG TARGETARCH
ARG TARGETVARIANT
ENV CGO_ENABLED=1
ENV CGO_CFLAGS="-D_LARGEFILE64_SOURCE"
ENV GOARCH=$TARGETARCH

RUN apk upgrade --no-cache --scripts=no apk-tools && \
    apk add --no-cache \
    gcc \
    musl-dev \
    libc-dev \
    make \
    git \
    wget \
    unzip \
    bash \
    curl

ENV CC=gcc

# Modules in their own layer, so a source-only change keeps them cached.
COPY go.mod go.sum download-modules.sh ./
RUN sh download-modules.sh docker

# libcronet ships inside the cronet-go lib module pinned in go.mod, so
# copy it out of the module cache: the library is exactly the go.mod
# version and go.sum has already verified it. (It used to be fetched
# from releases/latest with no verification at all.)
RUN CRONET_DIR=$(go list -m -f '{{.Dir}}' github.com/sagernet/cronet-go/lib/linux_${TARGETARCH}) && \
    cp "$CRONET_DIR/libcronet.so" ./libcronet.so && \
    chmod 755 ./libcronet.so

COPY . .
COPY --from=front-builder /app/frontend/dist/ /app/web/html/

RUN if [ "$TARGETARCH" = "arm" ]; then export GOARM=7; [ "$TARGETVARIANT" = "v6" ] && export GOARM=6; fi; \
    . ./build-tags.sh && \
    TAGS=$(tags_for docker) && \
    LDFLAGS=$(ldflags_for docker) && \
    go build -mod=readonly -ldflags="$LDFLAGS" -tags "$TAGS" -o xS-UI main.go

FROM alpine:3
LABEL org.opencontainers.image.authors="Sownix21"
ENV TZ=Asia/Tehran XSUI_BOT_PYTHON=/opt/telegram/bin/python
COPY telegram/requirements.txt /tmp/telegram-requirements.txt
WORKDIR /app
RUN set -ex && apk upgrade --no-cache --scripts=no apk-tools && \
    apk add --no-cache --upgrade bash ca-certificates nftables su-exec python3 py3-pip && \
    apk add --no-cache --virtual .bot-build build-base python3-dev linux-headers && \
    python3 -m venv /opt/telegram && /opt/telegram/bin/python -m pip install --no-cache-dir -r /tmp/telegram-requirements.txt && \
    apk del .bot-build && rm /tmp/telegram-requirements.txt && \
    addgroup -S -g 10001 xsui && \
    adduser -S -u 10001 -G xsui -h /app -s /sbin/nologin xsui
COPY --from=backend-builder /app/xS-UI /app/libcronet.so /app/
COPY --chmod=755 entrypoint.sh /app/

# Asks the binary, which reads the port the operator actually configured. A
# check with the port written in here goes red the moment they change it in the
# panel, and an orchestrator then kills a container that was working.
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD ["./xS-UI", "healthcheck"]

# The container still starts as root by default: a TUN inbound needs
# CAP_NET_ADMIN in the process's permitted set, and a panel port below 1024
# needs CAP_NET_BIND_SERVICE. Flipping the default would break both, silently,
# on every existing deployment. Set XSUI_UID (and optionally XSUI_GID) to have
# entrypoint.sh hand over to an unprivileged user instead -- see entrypoint.sh.
ENTRYPOINT [ "./entrypoint.sh" ]
