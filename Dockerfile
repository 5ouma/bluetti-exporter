FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

ARG TARGETPLATFORM

COPY --chown=0:0 --chmod=0555 $TARGETPLATFORM/bluetti-exporter /app/bluetti-exporter

EXPOSE 9198
HEALTHCHECK CMD ["/app/bluetti-exporter", "healthcheck"]
ENTRYPOINT ["/app/bluetti-exporter"]
