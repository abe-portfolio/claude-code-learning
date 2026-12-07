# 1 つの Dockerfile で 3 つのサンプルをビルドします。APP にパターン名を渡してください。
#   docker build --build-arg APP=orchestrator -t orchestrator .
FROM golang:1.25 AS build
ARG APP
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${APP}

# 実行イメージはシェルも無い distroless（攻撃面を最小化）
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
ENTRYPOINT ["/app"]
