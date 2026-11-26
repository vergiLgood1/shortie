FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/shortie ./cmd/shortie

# distroless/static already ships CA certificates, so outbound TLS (Resend) works.
FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/shortie /shortie
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/shortie"]
