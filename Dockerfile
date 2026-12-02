FROM --platform=$BUILDPLATFORM golang:alpine AS builder

RUN apk add --no-cache --no-progress make git

WORKDIR /src

COPY . /src

ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH make server

FROM alpine:latest

RUN apk add --no-cache --no-progress ca-certificates tzdata

COPY --from=builder /src/build/metatube-server /metatube-server

ENV GIN_MODE=release
ENV PORT=8080
# Pass TOKEN at runtime, not in the image.
# ENV TOKEN=""
ENV DSN=""
ENV REQUEST_TIMEOUT=""
ENV DB_MAX_IDLE_CONNS=0
ENV DB_MAX_OPEN_CONNS=0
ENV DB_PREPARED_STMT=0
ENV DB_AUTO_MIGRATE=0

EXPOSE 8080

ENTRYPOINT ["/metatube-server"]
