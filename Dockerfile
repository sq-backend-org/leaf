# ---- 构建阶段 ----
FROM golang:1.26-alpine AS builder

WORKDIR /src

# 先只拷依赖清单，命中缓存后依赖不会随源码变动重下
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# 静态编译，产物可放入 alpine / scratch
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/leaf ./cmd

# ---- 运行阶段 ----
FROM alpine:3.20

# ca-certificates 供 K8s API / Redis TLS 使用，tzdata 保证日志时间正确
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 app

WORKDIR /app
COPY --from=builder /out/leaf /app/leaf

USER app

# 8080 业务，9090 指标（6060 pprof 只监听回环，无需暴露）
EXPOSE 8080 9090

ENTRYPOINT ["/app/leaf"]
