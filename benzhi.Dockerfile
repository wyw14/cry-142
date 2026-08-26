FROM golang:1.26.2
WORKDIR /workspace
ENV GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
RUN go build -mod=vendor -o /usr/local/bin/onairmux ./cmd/onairmux
CMD ["/usr/local/bin/onairmux", "-addr", "0.0.0.0:21242", "-data", "/tmp/onairmux-data"]
