FROM golang:1.25-alpine AS builder

WORKDIR /app

ENV GOPROXY=https://goproxy.cn,https://proxy.golang.org,direct

COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
COPY web ./web  
COPY sql ./sql
COPY go.mod ./

RUN go mod init shortlink 2>/dev/null || true && \
    go get github.com/gin-gonic/gin@v1.9.1 && \
    go get github.com/go-redis/redis/v8@v8.11.5 && \
    go get github.com/jackc/pgx/v5/pgxpool@v5.5.5 && \
    go mod tidy

RUN go mod download && go mod verify

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/server/main.go

FROM alpine:latest  

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

COPY --from=builder /app/server .
COPY --from=builder /app/web ./web

EXPOSE 8080

CMD ["./server"]
