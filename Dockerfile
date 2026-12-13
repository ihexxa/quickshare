FROM node:lts AS build-fe
ADD . /quickshare
WORKDIR /quickshare
RUN rm -rf package-lock.json node_modules src/client/web/node_modules
RUN npm run build:fe

FROM golang:1.27.4 AS build-be
COPY --from=build-fe /quickshare /quickshare
WORKDIR /quickshare
RUN /quickshare/scripts/build_exec.sh

FROM debian:stable-slim
RUN groupadd -g 8686 quickshare
RUN useradd quickshare -u 8686 -g 8686 -m -s /bin/bash
RUN usermod -a -G quickshare root
COPY --from=build-be /quickshare/dist/quickshare /quickshare
ADD configs/demo.yml /quickshare
RUN mkdir -p /quickshare/root
RUN chgrp -R quickshare /quickshare
RUN chmod -R 0770 /quickshare
CMD ["/quickshare/start", "-c", "/quickshare/demo.yml"]
