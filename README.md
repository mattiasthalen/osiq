<div align="center">

![osiq](logo/osiq-banner.png)

**OSI → Qlik script generator.**

<!-- Row 1: Build Quality & Security -->
[![Build Status](https://github.com/mattiasthalen/osiq/actions/workflows/ci.yml/badge.svg)](https://github.com/mattiasthalen/osiq/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/codecov/c/github/mattiasthalen/osiq)](https://codecov.io/gh/mattiasthalen/osiq)
[![Go Report Card](https://goreportcard.com/badge/github.com/mattiasthalen/osiq)](https://goreportcard.com/report/github.com/mattiasthalen/osiq)
[![CodeQL](https://github.com/mattiasthalen/osiq/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/mattiasthalen/osiq/security/code-scanning)

<!-- Row 2: Project Metadata -->
[![Version](https://img.shields.io/github/v/release/mattiasthalen/osiq)](https://github.com/mattiasthalen/osiq/releases)
[![License](https://img.shields.io/github/license/mattiasthalen/osiq)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/mattiasthalen/osiq.svg)](https://pkg.go.dev/github.com/mattiasthalen/osiq)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mattiasthalen/osiq)](https://github.com/mattiasthalen/osiq/blob/main/go.mod)

<!-- Row 3: Community & Activity -->
[![GitHub stars](https://img.shields.io/github/stars/mattiasthalen/osiq?style=social)](https://github.com/mattiasthalen/osiq/stargazers)
[![Last Commit](https://img.shields.io/github/last-commit/mattiasthalen/osiq)](https://github.com/mattiasthalen/osiq/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

</div>

---

# osiq

OSI → Qlik script generator. Reads an [Open Semantic Interchange](https://github.com/open-semantic-interchange/OSI)
semantic model and generates a Qlik load script (`.qvs`): the associative data
model, metrics as script variables, dimensions as script variables.

OSI has no Qlik dialect and no Qlik converter — osiq is the missing piece. The
OSI model stays the single source of truth; osiq is one consumer behind it.

## Quickstart

    osiq generate --in model.osi.yaml --out app.qvs --config osiq.yaml

`osiq.yaml` maps OSI source databases to Qlik data connections:

    app:
      connections:
        tpcds: my_qlik_connection   # OSI database "tpcds" -> LIB CONNECT TO 'my_qlik_connection'
      default_connection: my_qlik_connection

Charts then use the generated variables: `$(vTotalSales)`, `$(vDimDYear)`, …

Anything osiq cannot faithfully translate becomes a commented
`// OSIQ-UNTRANSLATED` stub and (under `--strict`, the default) a non-zero
exit. osiq never emits guessed Qlik.

## Contract

Pinned to OSI `0.2.0.dev0` at upstream commit `056b5aad` — see
`internal/generate/osi/PROVENANCE.md`. Design spec:
`docs/superpowers/specs/2026-07-01-osiq-design.md`.

## Development

Built on the [ckeletin-go](https://github.com/peiman/ckeletin-go) scaffold:
`task build`, `task test`, `task check` (lint, arch, coverage, licenses).
