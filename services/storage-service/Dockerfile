# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 go build -o /out/storage-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/storage-service /usr/local/bin/storage-service
EXPOSE 9333
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/storage-service"]
