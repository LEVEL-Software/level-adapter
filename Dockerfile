FROM golang:1.27.4-alpine3.23 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY api ./api
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
RUN CGO_ENABLED=0 go build -o /out/level-adapter ./cmd/level-adapter

FROM alpine:3.23
RUN addgroup -g 10001 appgroup && adduser -D -u 10001 -G appgroup appuser
COPY --from=build /out/level-adapter /usr/local/bin/level-adapter
USER appuser
HEALTHCHECK none
CMD ["/usr/local/bin/level-adapter"]
