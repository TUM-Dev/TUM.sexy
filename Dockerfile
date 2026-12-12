FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /tumsexy .

FROM scratch
COPY --from=build /tumsexy /tumsexy
EXPOSE 80
HEALTHCHECK --start-period=10s --retries=5 CMD ["/tumsexy", "-healthcheck"]
ENTRYPOINT ["/tumsexy"]
