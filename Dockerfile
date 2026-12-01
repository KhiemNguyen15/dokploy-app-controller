FROM golang:1.27.4-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dokploy-app-controller ./cmd/bot

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/dokploy-app-controller /dokploy-app-controller
ENTRYPOINT ["/dokploy-app-controller"]
