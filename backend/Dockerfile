FROM golang:alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api

FROM alpine:3.20
WORKDIR /app
COPY --from=build /api /api
RUN mkdir -p /app/uploads/videos && chown -R nobody:nobody /app/uploads
USER nobody
EXPOSE 8080
CMD ["/api"]
