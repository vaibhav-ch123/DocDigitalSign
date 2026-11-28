FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api && CGO_ENABLED=0 go build -o /out/migrate ./cmd/migrate

FROM alpine:3.22 AS runtime
RUN apk add --no-cache qpdf poppler-glib pango font-dejavu

FROM runtime AS render-build
COPY --from=build /usr/local/go /usr/local/go
ENV PATH="/usr/local/go/bin:${PATH}"
RUN apk add --no-cache gcc musl-dev pkgconf poppler-dev cairo-dev pango-dev
WORKDIR /src
COPY go.mod go.sum ./
COPY internal/pdfmodel ./internal/pdfmodel
COPY cmd/renderpdf ./cmd/renderpdf
RUN go build -o /out/renderpdf ./cmd/renderpdf

FROM runtime
WORKDIR /app
COPY --from=build /out/ ./
COPY --from=render-build /out/renderpdf /usr/local/bin/renderpdf
COPY migrations ./migrations
USER 65532:65532
CMD ["/app/api"]
