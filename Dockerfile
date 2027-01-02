FROM golang:1.24-alpine AS builder

ARG VERSION
ARG GIT_COMMITSHA
WORKDIR /build
# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum
# Verify module integrity and cache deps before building and copying source
RUN go mod download && go mod verify
# Copy the go source
COPY main.go main.go
COPY internal/ internal/
COPY nsm/ nsm/
# Build
RUN CGO_ENABLED=0 GOOS=linux GO111MODULE=on go build -trimpath -ldflags="-w -s -X main.version=$VERSION -X main.gitsha=$GIT_COMMITSHA" -a -o meshery-nsm main.go

# Use distroless as minimal base image to package the manager binary
# Refer to https://github.com/GoogleContainerTools/distroless for more details
FROM gcr.io/distroless/static:nonroot
ENV DISTRO="debian"
WORKDIR /home/nonroot/.meshery
COPY --from=builder --chown=nonroot:nonroot /build/meshery-nsm .
USER nonroot:nonroot
ENTRYPOINT ["./meshery-nsm"]
