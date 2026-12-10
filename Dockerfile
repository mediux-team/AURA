############################################################################
##### Stage 1: Build the web UI, once on the build machine as it's the same for every platform
############################################################################
FROM --platform=$BUILDPLATFORM node:alpine AS frontend-builder

# Set the working directory
WORKDIR /frontend

# Copy the package.json and package-lock.json files
COPY frontend/package*.json ./

# Install the dependencies
RUN npm ci

# Copy the source code
COPY frontend/ ./

# Get the version and build details from build arguments/environment variables
ARG APP_VERSION=dev
ARG APP_COMMIT=""
ARG APP_BUILD_NUMBER=""
ARG APP_BUILD_DATE=""

# Set environment variables, the web UI shows them
ENV VITE_APP_VERSION=${APP_VERSION}
ENV VITE_APP_COMMIT=${APP_COMMIT}
ENV VITE_APP_BUILD_NUMBER=${APP_BUILD_NUMBER}
ENV VITE_APP_BUILD_DATE=${APP_BUILD_DATE}

# Build the web UI into /backend/web/dist, where the backend embeds it
RUN npm run build

############################################################################
##### Stage 2: Build the backend with the web UI in it, on the build machine for every platform
############################################################################
FROM --platform=$BUILDPLATFORM golang:alpine AS backend-builder

# Set the working directory
WORKDIR /backend

# Copy the go.mod and go.sum files
COPY backend/go.mod backend/go.sum ./

# Download the dependencies
RUN go mod download

# Copy the source code
COPY backend/ ./

# Copy the built web UI
COPY --from=frontend-builder /backend/web/dist ./web/dist

# Get the version and build details from build arguments/environment variables
ARG APP_VERSION=dev
ARG APP_COMMIT=""
ARG APP_BUILD_NUMBER=""
ARG APP_BUILD_DATE=""

# The platform being built for, set by docker buildx
ARG TARGETOS
ARG TARGETARCH

# Build the application in pure Go, so it cross-compiles without emulation
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w -X main.APP_VERSION=$APP_VERSION -X main.APP_COMMIT=$APP_COMMIT -X main.APP_BUILD_NUMBER=$APP_BUILD_NUMBER -X main.APP_BUILD_DATE=$APP_BUILD_DATE" -o main .

############################################################################
##### Stage 3: Build the final image
############################################################################
FROM alpine AS final

# Set the working directory
WORKDIR /app

# Install CA certificates and tzdata for timezone support
RUN apk add --no-cache ca-certificates tzdata

# Copy the application from the builder stage, the web UI is inside it
COPY --from=backend-builder /backend/main .

# Set environment variables
ENV HOME=/tmp
ENV XDG_CACHE_HOME=/tmp/.cache

# The web interface and API, PORT changes it
EXPOSE 3000

# Check that aura is running and can read its database
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
	CMD wget -q -O /dev/null "http://127.0.0.1:${PORT:-3000}/api/health" || exit 1

CMD ["/app/main"]
