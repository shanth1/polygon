FROM golang:1.25-alpine AS build
WORKDIR /src
COPY core/go.mod core/go.sum ./
RUN go mod download
COPY core/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/polygon ./cmd/polygon

FROM alpine:3.22
COPY --from=build /out/polygon /usr/local/bin/polygon
COPY configs/scenario.example.yaml /etc/polygon/scenario.yaml
ENTRYPOINT ["/usr/local/bin/polygon"]
CMD ["--mode=docker", "--config=/etc/polygon/scenario.yaml", "--addr=:8080"]
