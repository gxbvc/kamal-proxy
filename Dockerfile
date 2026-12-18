# GXB build (gxb-5, branch gxb/v0.10.5; upstream v0.10.5 for Kamal 2.13 and GHSA-g5gj-723m-2f9x, GHSA-g8jf-9mcc-x4f2,
# plus GXB's request-log query names only; lane 167, Dec 18): built by node-b1's gxb-deploy image-push on law-ci from the
# Forgejo mirror gxb/kamal-proxy. Bases are node-b1's mirrors pinned by digest (golang 1.27.5 and ubuntu noble-20261214,
# linux/amd64); Go modules are vendored (the builder has no Go proxy). The whole test suite runs in the build: a failed
# test stops the build, and the summary is kept in the image at /usr/local/share/kamal-proxy-gxb/go-test.txt.
FROM node-b1.tail478d01.ts.net/img-kamal-proxy/golang:1.27.5@sha256:6fe2543c0b54c17b8b2f76b53fa15c6b4136bcf5bbb2f3f142546d688ca39ae8 AS build

WORKDIR /app

COPY . .
ENV GOFLAGS=-mod=vendor GOTOOLCHAIN=local GOPROXY=off
RUN go test ./... > /app/go-test.txt 2>&1; rc=$?; cat /app/go-test.txt; exit $rc
ARG VERSION=dev
RUN make build VERSION=$VERSION

FROM node-b1.tail478d01.ts.net/img-kamal-proxy/ubuntu:noble-20261214@sha256:2cdbdced2e493da98397988c0b9d4da21e8d4e4294a9bda51ee17d2df95e246a AS base

RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get -y upgrade && rm -rf /var/lib/apt/lists/*

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /app/bin/kamal-proxy /usr/local/bin/
COPY --from=build /app/go-test.txt /usr/local/share/kamal-proxy-gxb/go-test.txt

# GXB gxb-4 (Dec 18): Kamal prunes old proxy containers by this label before `proxy reboot` (basecamp's image sets it)
LABEL org.opencontainers.image.title=kamal-proxy

EXPOSE 80 443

RUN useradd kamal-proxy \
    && mkdir -p /home/kamal-proxy/.config/kamal-proxy \
    && chown -R kamal-proxy:kamal-proxy /home/kamal-proxy

USER kamal-proxy:kamal-proxy

CMD ["kamal-proxy", "run"]
