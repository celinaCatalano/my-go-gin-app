FROM golang:1.24-alpine AS build

WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/my-go-gin-app .

FROM alpine:3.21
RUN addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/my-go-gin-app /app/my-go-gin-app
USER app
EXPOSE 8080
ENV PORT=8080
ENTRYPOINT ["/app/my-go-gin-app"]
