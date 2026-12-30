FROM node:26-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod *.go ./
# CGO_ENABLED=0: program bez zależności od bibliotek systemu, bo ostatni obraz ich nie ma
RUN CGO_ENABLED=0 go build -o /server .

FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /app
COPY --from=server /server ./
COPY --from=web /web/dist ./web/dist
EXPOSE 8080
CMD ["./server"]
