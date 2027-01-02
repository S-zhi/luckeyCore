FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN GOFLAGS="-p=2" go mod download
COPY . .
RUN CGO_ENABLED=0 go build -p 2 -trimpath -o /out/luckeyCore .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S lucky && adduser -S -G lucky -h /home/lucky lucky \
    && mkdir -p /app/logs /data/weights /data/datasets \
    && chown -R lucky:lucky /app /data
WORKDIR /app
COPY --from=builder /out/luckeyCore /usr/local/bin/luckeyCore
ENV STORAGE_ROOT=/data
USER lucky
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/luckeyCore"]
