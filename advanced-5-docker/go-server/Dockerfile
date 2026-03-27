FROM golang:1.25-alpine

WORKDIR /app


COPY go.mod go.sum ./

RUN go mod download


COPY go-server/ ./go-server/

WORKDIR /app/go-server

RUN go build -o server .

EXPOSE 50051

CMD ["./server"]