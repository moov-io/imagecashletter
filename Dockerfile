FROM golang:1.27 AS builder
WORKDIR /go/src/github.com/moov-io/imagecashletter
RUN apt-get update && apt-get install -y make gcc g++
COPY . .
RUN make build-server

FROM debian:stable-slim
LABEL maintainer="Moov <oss@moov.io>"
RUN apt-get update && apt-get upgrade -y && apt-get install -y ca-certificates

COPY --from=builder /go/src/github.com/moov-io/imagecashletter/bin/server /bin/server
# USER moov

EXPOSE 8083/tcp
EXPOSE 9093/tcp

ENTRYPOINT ["/bin/server"]
