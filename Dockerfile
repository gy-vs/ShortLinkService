FROM golang:1.23-alpine

WORKDIR /app

ENV GOPROXY=https://goproxy.cn,direct

COPY . .

RUN apk add --no-cache git 2>/dev/null || true

EXPOSE 8080

CMD sh -c 'go mod tidy && go run main.go'