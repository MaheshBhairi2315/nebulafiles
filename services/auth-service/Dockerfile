# syntax=docker/dockerfile:1
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 go build -o /out/auth-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/auth-service /usr/local/bin/auth-service
EXPOSE 8082
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/auth-service"]
