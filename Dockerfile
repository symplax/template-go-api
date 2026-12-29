# Built in one image, run from a small one that holds little more than the program.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api .

FROM alpine:3.24
COPY --from=build /api /usr/local/bin/api
ENV PORT=8080
EXPOSE 8080
USER nobody
CMD ["api"]
