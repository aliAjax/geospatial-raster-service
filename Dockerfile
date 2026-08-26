FROM golang:1.23-alpine AS build
WORKDIR /src
COPY . .
RUN go build -trimpath -o /out/georaster ./cmd/georaster
FROM alpine:3.20
COPY --from=build /out/georaster /usr/local/bin/georaster
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/georaster"]
