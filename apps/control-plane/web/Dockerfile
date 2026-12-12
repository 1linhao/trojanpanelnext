FROM nginx:1.20-alpine
LABEL maintainer="jonsosnyan <https://jonssonyan.com>"
RUN mkdir -p /tpdata/trojan-panel-ui/
WORKDIR /tpdata/trojan-panel-ui/
ENV TZ=Asia/Shanghai
COPY index-cache.conf /etc/nginx/conf.d/index-cache.conf
COPY dist/ .
ENTRYPOINT nginx -g 'daemon off;'
