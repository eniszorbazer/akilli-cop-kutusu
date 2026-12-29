FROM golang:1.24-alpine AS derle
WORKDIR /src
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o /backend .

FROM alpine:3.20
RUN apk add --no-cache tzdata
COPY --from=derle /backend /backend
EXPOSE 8080
CMD ["/backend"]
