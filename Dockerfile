FROM golang:1.27-alpine

RUN apk add --no-cache bash make \
    && adduser -D -u 10001 tester

ENV GOCACHE=/tmp/go-build

USER tester
WORKDIR /app/test

ENTRYPOINT ["make", "test"]
