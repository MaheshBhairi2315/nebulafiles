# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 go build -o /out/replication-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/replication-service /usr/local/bin/replication-service
EXPOSE 8085
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/replication-service"]
