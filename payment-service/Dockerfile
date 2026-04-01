FROM golang:1.23-alpine

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . ./
RUN go build -o /app/service ./cmd

EXPOSE 8081
CMD ["/app/service"]
