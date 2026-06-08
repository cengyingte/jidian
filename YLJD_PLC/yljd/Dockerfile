# 第一阶段：构建Golang应用
FROM --platform=$BUILDPLATFORM golang:1.21-bookworm AS builder

ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG BUILDPLATFORM

ENV GO111MODULE=on

ENV GOPROXY=https://goproxy.cn,direct

# 设置工作目录
WORKDIR /app

# 复制项目文件
COPY . .

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    ca-certificates \
    gcc \
    gcc-aarch64-linux-gnu \
    libc6-dev-arm64-cross \
    gcc-arm-linux-gnueabihf \
    libc6-dev-armhf-cross \
    && rm -rf /var/lib/apt/lists/*

# 构建Golang应用
RUN set -eu; \
    TARGETOS="${TARGETOS:-linux}"; \
    TARGETARCH="${TARGETARCH:-amd64}"; \
    TARGETVARIANT="${TARGETVARIANT:-}"; \
    CC=gcc; \
    GOARM_FLAG=""; \
    if [ "${TARGETARCH}" = "arm64" ]; then CC=aarch64-linux-gnu-gcc; fi; \
    if [ "${TARGETARCH}" = "arm" ]; then CC=arm-linux-gnueabihf-gcc; GOARM_FLAG="7"; fi; \
    if [ "${TARGETARCH}" = "arm" ] && [ -n "${TARGETVARIANT}" ]; then GOARM_FLAG="${TARGETVARIANT#v}"; fi; \
    CGO_ENABLED="1" CC="${CC}" GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" GOARM="${GOARM_FLAG}" \
    go build -ldflags='-s -w' -o yljd .

RUN ls -l /app

# 第二阶段：运行时环境
FROM --platform=$TARGETPLATFORM debian:bookworm-slim

ARG TARGETPLATFORM

# 安装必要的依赖
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    libc6 \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# 设置工作目录
WORKDIR /app

# 从第一阶段的镜像中复制构建好的应用
COPY --from=builder /app/yljd .
COPY --from=builder /app/conf ./conf
COPY --from=builder /app/dist ./dist

# 暴露应用端口
EXPOSE 8081

# 定义容器启动时执行的命令
CMD ["./yljd"]
