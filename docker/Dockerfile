# Build
FROM golang:alpine3.24 AS build

WORKDIR /app
RUN apk add --no-cache git && \
    git clone https://github.com/dav-idka-j/Kantan . && \
    apk del git

RUN CGO_ENABLED=1 go build cmd/kantan/main.go -o kantan

# Runtime
FROM alpine:3.24

WORKDIR /home/kantan/app

COPY --from=build /app/kantan .

RUN mkdir -p configs && mkdir -p data && chown kantan:kantan .
USER kantan

EXPOSE 24454

CMD ["/app/kantan"]
