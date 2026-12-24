FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod .
COPY cmd cmd
COPY internal internal
ARG SERVICE
RUN CGO_ENABLED=0 go build -o /server ./cmd/$SERVICE
FROM scratch
COPY --from=build /server /server
USER 65532
ENTRYPOINT ["/server"]
