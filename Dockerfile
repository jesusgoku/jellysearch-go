FROM golang:1.24-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o jellysearch .

# FROM alpine:latest
FROM gcr.io/distroless/static-debian12:latest

WORKDIR /root

COPY --from=build /app/jellysearch ./

EXPOSE 5000

CMD ["./jellysearch", "server"]