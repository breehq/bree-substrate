FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /ballast .

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /ballast /ballast
USER 0
ENTRYPOINT ["/ballast"]
