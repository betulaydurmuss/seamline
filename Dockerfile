FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/seamline ./cmd/seamline

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/seamline /usr/local/bin/seamline
USER nonroot:nonroot
EXPOSE 8777
ENTRYPOINT ["/usr/local/bin/seamline"]
# The panel needs a token here: -e SEAMLINE_TOKEN=...
CMD ["serve", "-addr", "0.0.0.0:8777", "-listen-any"]
