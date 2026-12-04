FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /tumsexy .

# Not scratch: the compose healthcheck needs wget.
FROM alpine:3.23
COPY --from=build /tumsexy /tumsexy
EXPOSE 80
ENTRYPOINT ["/tumsexy"]
