FROM golang:1.26 AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG SERVICE

RUN mkdir -p /out && \
    CGO_ENABLED=0 go build -o /out/service ./cmd/${SERVICE} && \
    ls -l /out/service && \
    test -x /out/service

FROM alpine:3.22

WORKDIR /app

COPY --from=build /out/service /app/service
COPY config.docker.yaml .
COPY internal/pb/swagger ./internal/pb/swagger

ENV configPath=/app/config.docker.yaml
ENV swaggerPath=/app/internal/pb/swagger/link_api/links.swagger.json

CMD ["./service"]