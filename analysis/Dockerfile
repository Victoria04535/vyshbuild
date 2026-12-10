FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY analysis ./analysis
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /app ./analysis

FROM alpine:3.21
COPY --from=build /app /app
ENTRYPOINT ["/app"]