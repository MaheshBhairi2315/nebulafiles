# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 go build -o /out/snapshot-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/snapshot-service /usr/local/bin/snapshot-service
EXPOSE 8084
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/snapshot-service"]
