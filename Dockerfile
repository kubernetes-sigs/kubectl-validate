FROM golang:1.25-alpine AS builder

WORKDIR /workspace
COPY . .
RUN CGO_ENABLED=0 go build -mod=vendor -o /kubectl-validate .

FROM scratch

COPY --from=builder /kubectl-validate /kubectl-validate

ENTRYPOINT ["/kubectl-validate"]
