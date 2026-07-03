FROM golang:1.26-alpine

WORKDIR /app

RUN go install github.com/air-verse/air@latest

COPY go.mod ./
RUN go mod download

COPY .air.toml ./

EXPOSE 8000
EXPOSE 2345

CMD ["air", "-c", ".air.toml"]