FROM golang:1.25.1

WORKDIR /code

COPY go.mod go.sum ./

RUN go mod download
RUN go install github.com/air-verse/air@latest

COPY . .

RUN go build -o output cmd/server/main.go

CMD ["air", "-c", ".air.toml"]