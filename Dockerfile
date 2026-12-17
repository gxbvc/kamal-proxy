# GXB build (gxb-2, branch gxb/v0.10.2-b; lane 167, Dec 17): built by node-b1's gxb-deploy image-push on law-ci from the
# Forgejo mirror gxb/kamal-proxy. Bases are node-b1's mirrors pinned by digest (golang 1.27.1 and ubuntu noble-20251013,
# linux/amd64); Go modules are vendored (the builder has no Go proxy). The whole test suite runs in the build: a failed
# test stops the build, and the summary is kept in the image at /usr/local/share/kamal-proxy-gxb/go-test.txt.
FROM node-b1.tail478d01.ts.net/img-kamal-proxy/golang:1.27.1@sha256:8b6d507b46291cf17022e79e4edcc7fefb0ee1cd66ad40088a55e429552d6f05 AS build

WORKDIR /app

COPY . .
ENV GOFLAGS=-mod=vendor GOTOOLCHAIN=local GOPROXY=off
RUN go test ./... > /app/go-test.txt 2>&1; rc=$?; cat /app/go-test.txt; exit $rc
ARG VERSION=dev
RUN make build VERSION=$VERSION

FROM node-b1.tail478d01.ts.net/img-kamal-proxy/ubuntu:noble-20251013@sha256:4fdf0125919d24aec972544669dcd7d6a26a8ad7e6561c73d5549bd6db258ac2 AS base

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /app/bin/kamal-proxy /usr/local/bin/
COPY --from=build /app/go-test.txt /usr/local/share/kamal-proxy-gxb/go-test.txt

EXPOSE 80 443

RUN useradd kamal-proxy \
    && mkdir -p /home/kamal-proxy/.config/kamal-proxy \
    && chown -R kamal-proxy:kamal-proxy /home/kamal-proxy

USER kamal-proxy:kamal-proxy

CMD ["kamal-proxy", "run"]
