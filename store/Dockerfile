FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY store ./store
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /app ./store

FROM alpine:3.21
COPY --from=build /app /app
ENTRYPOINT ["/app"]