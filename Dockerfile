FROM golang:1.25-alpine3.23

WORKDIR /app
COPY . /app/

RUN go build -o main ./cmd/argos

CMD ["/app/main"]
