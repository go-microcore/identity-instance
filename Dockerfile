FROM gcr.io/distroless/static:nonroot
ARG TARGETARCH
WORKDIR /
COPY --chmod=755 bin/identity-instance_linux_${TARGETARCH} /identity-instance
ENTRYPOINT ["/identity-instance"]
CMD ["help"]
