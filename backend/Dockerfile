FROM golang:1.27.4-alpine AS builder

WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct

COPY go.mod go.sum ./
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o task-manager .

FROM scratch

WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct

COPY --from=builder /app/task-manager /app/task-manager

EXPOSE 8080

USER 10001:10001

ENTRYPOINT ["/app/task-manager"]
