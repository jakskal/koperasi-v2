FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk --no-cache add ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /tmp/koperasi-server ./cmd/rest

FROM alpine:3.22

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata

ENV TZ=Asia/Jakarta
ENV ADDR=:8080

COPY --from=builder /tmp/koperasi-server /app/server

EXPOSE 8080

CMD ["/app/server"]
