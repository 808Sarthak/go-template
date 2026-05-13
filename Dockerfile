FROM golang:1.26-alpine
ENV GOTOOLCHAIN=auto
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64     go build -tags migrate -o /bin/app ./cmd/app
COPY --from=busybox:1.36 /bin/sh /bin/sh
CMD ["/bin/app"]
