FROM golang:1.25-alpine AS builder
RUN apk update && apk add ca-certificates tzdata
ARG BUILD_DATE=unknown
WORKDIR /go/src/app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Static build required so that we can safely copy the binary over.
RUN CGO_ENABLED=0 go install -ldflags "-extldflags '-static' -X 'main.buildDate=${BUILD_DATE}'"

FROM scratch
COPY --from=builder /go/bin/BugNetSyncService /BugNetSyncService
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

ARG VERSION=unknown
ENV APPLICATION_VERSION=$VERSION
ENV TZ=Europe/Moscow
ENTRYPOINT ["/BugNetSyncService"]
