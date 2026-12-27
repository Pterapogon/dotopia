FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=secret,id=ca if [ -f /run/secrets/ca ]; then export SSL_CERT_FILE=/run/secrets/ca; fi && go mod download
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build go test ./... && CGO_ENABLED=0 go build -o /server .

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --chmod=444 --from=office /office.tmj /office.tmj
COPY --from=build /server /server
USER 65532
ENTRYPOINT ["/server"]
