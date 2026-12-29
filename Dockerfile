FROM node:22 AS web
WORKDIR /src
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1 AS api
WORKDIR /src
COPY backend/go.* ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /server /server
COPY --from=web /src/dist /web
ENV STATIC_DIR=/web APP_ENV=production
EXPOSE 8080
ENTRYPOINT ["/server"]
