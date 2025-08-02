FROM golang:1.24-alpine3.22 AS builder

WORKDIR /src

COPY go.mod .
COPY go.sum .
COPY main.go .

RUN go get && go build -o echosvc .

FROM alpine:3.22

WORKDIR /svc

COPY --from=builder /src/echosvc .

VOLUME /opt/log
ENV PORT=3000 
ENV APP_PORT=":${PORT}"

SHELL [ "/bin/sh", "-c" ]
CMD ./echosvc 2>&1 | tee /opt/log/app.log

