<h1 align="center">BLUETTI Exporter</h1>

<div align="center">

**🔋 Prometheus exporter for BLUETTI Cloud telemetry**

<br />

[![GitHub Release](https://img.shields.io/github/v/release/5ouma/bluetti-exporter?label=Release&style=flat-square)](https://github.com/5ouma/bluetti-exporter/releases)
![GitHub Downloads](https://img.shields.io/github/downloads/5ouma/bluetti-exporter/total?label=Downloads&style=flat-square)
[![Go Docs](https://godoc.org/github.com/golang/gddo?status.svg)](https://pkg.go.dev/github.com/5ouma/bluetti-exporter)
<br />
[![CI](https://img.shields.io/github/actions/workflow/status/5ouma/bluetti-exporter/ci.yml?label=CI&style=flat-square)](https://github.com/5ouma/bluetti-exporter/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/actions/workflow/status/5ouma/bluetti-exporter/release.yml?label=Release&style=flat-square)](https://github.com/5ouma/bluetti-exporter/actions/workflows/release.yml)
[![pre-commit](https://img.shields.io/github/actions/workflow/status/5ouma/bluetti-exporter/pre-commit.yml?label=pre-commit&style=flat-square)](https://github.com/5ouma/utils/actions/workflows/bluetti-exporter.yml)
[![codecov](https://codecov.io/gh/5ouma/bluetti-exporter/graph/badge.svg)](https://codecov.io/gh/5ouma/bluetti-exporter)

![Repobeats Analytics Image](https://repobeats.axiom.co/api/embed/6cb4292be68dbff2d449774fc9b9662ba525eeaa.svg)

</div>

<br /><br />

## 📋 Prerequisites

1. Create an app at [open.bluetti.com](https://open.bluetti.com/developers)
2. Grant permission for:
   - `telemetry.userTelemetryDeviceList`
   - `telemetry.deviceReportedData`

<br /><br />

## 📊 Usage

Prepare `compose.yml` file like below and run `docker compose up -d`:

```yml
services:
  bluetti-exporter:
    image: ghcr.io/5ouma/bluetti-exporter:v0.0.0
    environment:
      BLUETTI_APP_KEY: $BLUETTI_APP_KEY
      BLUETTI_APP_SECRET: $BLUETTI_APP_SECRET
      # PORT: 9198
      # POLL_INTERVAL: 1m
```

<br /><br />

## 🆘 Help

- [**⚠️ Issues**]: Feature Requests or Bug Reports
- [**💬 Discussions**]: General Chats or Questions
- [**🛡️ Security Advisories**]: Security Issues that should not be public

[**⚠️ Issues**]: https://github.com/5ouma/bluetti-exporter/issues/new/choose
[**💬 Discussions**]: https://github.com/5ouma/bluetti-exporter/discussions/new/choose
[**🛡️ Security Advisories**]: https://github.com/5ouma/bluetti-exporter/security/advisories/new

<br /><br />

## 🎽 Contributing

I happily welcome your contributions! Before you contribute, I would recommend
reading [CONTRIBUTING.md](./.github/CONTRIBUTING.md) for a better development
experience.
