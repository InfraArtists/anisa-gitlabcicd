FROM nginx:alpine

ARG APP_VERSION=dev

COPY index.html /usr/share/nginx/html/index.html

RUN echo "$APP_VERSION" > /usr/share/nginx/html/version.txt

