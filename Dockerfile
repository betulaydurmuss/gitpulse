FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/gitpulse ./cmd/gitpulse

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/gitpulse /usr/local/bin/gitpulse
USER nonroot:nonroot
EXPOSE 8745
ENTRYPOINT ["/usr/local/bin/gitpulse"]
CMD ["serve", "-demo", "-addr", "0.0.0.0:8745", "-listen-any"]
