# Generic multi-stage build for DevLens Go services.
# Build context = repository root; pass SERVICE=<name> as build arg.
ARG SERVICE

FROM golang:1.23-bookworm AS build
ARG SERVICE
WORKDIR /src
# Copy the shared library and the service being built. The service's go.mod
# has a replace directive pointing at ../shared, so no workspace file is needed.
COPY services/shared services/shared
COPY services/$SERVICE services/$SERVICE
RUN cd services/$SERVICE && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot
ARG SERVICE
COPY --from=build /out/app /app
ENV REPOSITORY_ROOT=/data/repos
WORKDIR /data
EXPOSE 8080
ENTRYPOINT ["/app"]
