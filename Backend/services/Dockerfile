# One Dockerfile for every Go service: --build-arg SERVICE=<name>
# Build context: Backend/
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.work* ./
COPY libs/ libs/
COPY gen/ gen/
COPY services/ services/
ARG SERVICE
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./services/${SERVICE}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
ENTRYPOINT ["/app"]
