FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod ./
COPY hello ./hello
RUN CGO_ENABLED=0 go build -mod=mod -o /hello ./hello

FROM scratch
COPY --from=build /hello /hello
ENTRYPOINT ["/hello"]