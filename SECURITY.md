# Security Policy

## Reporting a vulnerability

Use [GitHub’s private vulnerability reporting form](https://github.com/bortiz-101/go-acis/security/advisories/new)
to report a suspected vulnerability in go-acis. Please keep the details out
of public issues, pull requests, and discussions.

Include what you know:

- The affected commit SHA and how you run the service.
- The affected route, the expected behavior, and what happened instead.
- Steps to reproduce the problem locally, including a minimal JSON request
  and a sample upstream response if relevant.
- The potential impact and any conditions needed to trigger the problem.

Remove credentials, tokens, and personal data from examples and logs.
If reproduction depends on ACIS, use a local stub rather than testing
against the live ACIS service.

## Supported versions

Only the latest commit on `main` receives security fixes. If you run an
older revision, update to the latest `main` to receive fixes.

## Automated checks

On pull requests targeting `main` and pushes to `main`, the
[CI workflow](.github/workflows/ci.yml) runs `govulncheck` to check for
known Go vulnerabilities, verifies downloaded modules with `go mod verify`,
and runs tests with the Go race detector. Please report suspected
vulnerabilities even if these checks pass.
