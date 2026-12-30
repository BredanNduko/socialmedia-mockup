FROM golang:1.25-alpine AS build
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o /server .

FROM alpine:3
RUN adduser -D forum && mkdir /data && chown forum /data
COPY --from=build /server /server
USER forum
# The database is kept in /data. Mount a volume there to keep it between runs.
WORKDIR /data
EXPOSE 8080
CMD ["/server"]
