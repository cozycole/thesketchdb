# --- main site assets ---
FROM node:22-alpine AS assets
WORKDIR /app/ui

COPY ./ui/package*.json ./
RUN npm ci

COPY ./ui ./
RUN npm run build


# --- CMS build ---
FROM node:22-alpine AS cms_build
WORKDIR /cms

COPY ./cms/package*.json ./
RUN npm ci

COPY ./cms ./
RUN npm run build


# --- Go build ---
FROM golang:1.24 AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=assets /app/ui/dist ./dist
COPY --from=cms_build /cms/dist ./cmsdist

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o ./bin/web-app ./cmd/web


# --- runtime ---
FROM alpine:3.22
RUN apk --no-cache add ca-certificates
WORKDIR /app

COPY --from=build /app/bin/web-app ./web-app
COPY --from=build /app/dist /tmp/dist
COPY --from=build /app/cmsdist ./cmsdist

EXPOSE 8080

ENTRYPOINT ["sh", "-c", "mkdir -p /app/dist && cp -r /tmp/dist/. /app/dist/ && exec /app/web-app --addr 0.0.0.0:8080"]
