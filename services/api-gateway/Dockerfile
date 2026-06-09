# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api-gateway ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api-gateway /usr/local/bin/api-gateway
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/api-gateway"]
