FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -p=1 -trimpath -ldflags="-s -w" -o /out/api ./cmd/api && CGO_ENABLED=0 go build -p=1 -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate && CGO_ENABLED=0 go build -p=1 -trimpath -ldflags="-s -w" -o /out/create-admin ./cmd/create-admin

FROM alpine:3.23@sha256:85fe1e81d6758c208f3e1eed4338a1997e19d4be002d4dd32d3100c9a8c010a0
COPY docker/runtime-packages /tmp/runtime-packages
RUN echo https://dl-4.alpinelinux.org/alpine/v3.23/main > /etc/apk/repositories && xargs apk --no-cache --timeout 45 add --upgrade < /tmp/runtime-packages
RUN test -s /etc/ssl/certs/ca-certificates.crt && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/api ./api
COPY --from=build /out/migrate ./migrate
COPY --from=build /out/create-admin ./create-admin
COPY database/migrations ./migrations
USER app
EXPOSE 8080
CMD ["./api"]
