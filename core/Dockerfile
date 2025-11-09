FROM golang:1.24
WORKDIR /app
COPY go.mod go.sum ./
RUN go.mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linus go build -o /llo ./cmd/server
EXPOSE 8080
CMD ["/llo"]