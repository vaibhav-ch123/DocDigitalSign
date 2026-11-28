FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api && CGO_ENABLED=0 go build -o /out/migrate ./cmd/migrate

FROM alpine:3.22
RUN apk add --no-cache qpdf
WORKDIR /app
COPY --from=build /out/ ./
COPY migrations ./migrations
USER 65532:65532
CMD ["/app/api"]
