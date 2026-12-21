# syntax=docker/dockerfile:1

# Frontend assets: Vite writes public/build, which the Go binary embeds.
FROM node:24-alpine AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /app/public/build ./public/build
RUN CGO_ENABLED=0 go build -o app .

# Local development: the build stage plus Node, run with `npm run dev`
# (air rebuilds and restarts the server and the queue, Vite serves the panel).
FROM build AS dev
RUN apk add --no-cache nodejs npm
RUN npm ci

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /app/app ./app
RUN mkdir -p storage/logs storage/framework/sessions storage/framework/views storage/app/public
ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8080
EXPOSE 8080
CMD ["./app"]
