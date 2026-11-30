# Build
FROM golang:alpine3.24 AS build

WORKDIR /app
RUN apk add --no-cache git build-base && \
    git clone https://github.com/dav-idka-j/Kantan . && \
    apk del git

RUN CGO_ENABLED=1 go build -o kantan cmd/kantan/main.go

# Runtime
FROM alpine:3.24

RUN addgroup -S kantan && adduser -S -G kantan kantan

WORKDIR /home/kantan/app

COPY --from=build /app/kantan .

RUN mkdir -p configs && mkdir -p data && chown kantan:kantan .
USER kantan

EXPOSE 24454

CMD ["/home/kantan/app/kantan"]
