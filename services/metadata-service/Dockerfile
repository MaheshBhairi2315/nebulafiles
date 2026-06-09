# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 go build -o /out/metadata-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/metadata-service /usr/local/bin/metadata-service
EXPOSE 8081
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/metadata-service"]
