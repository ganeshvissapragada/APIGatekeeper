FROM golang:1.20-bullseye
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=1 go build -o /rate-limiter-server
EXPOSE 8081
CMD [ "/rate-limiter-server" ]