# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.x     | :white_check_mark: |
| < 1.0   | :x:                |

## Reporting a Vulnerability

If you discover a security vulnerability in `donothing`, please **do not** open
a public GitHub issue.

### Private Disclosure

Report vulnerabilities via one of the following channels:

1. **GitHub Private Advisory** — Use the
   [Security Advisories](https://github.com/jmonte/donothing/security/advisories/new)
   page to open a private report directly on GitHub.

2. **Email** — Send a description of the issue to **security@example.com** with
   the subject line `[donothing] Security Vulnerability`.

Please include:

- A description of the vulnerability and its potential impact
- Steps to reproduce or a proof-of-concept
- The version(s) affected
- Any suggested mitigations (optional)

### Response Timeline

| Milestone | Target |
|---|---|
| Acknowledgement | Within 48 hours |
| Initial triage | Within 5 business days |
| Fix / patch | Within 30 days (critical), 90 days (moderate/low) |
| Public disclosure | After patch is released, coordinated with reporter |

We will credit reporters in the release notes unless they prefer to remain anonymous.

## Security Design Notes

`donothing` has zero external runtime dependencies, which eliminates an entire
class of supply-chain vulnerabilities. The package performs no I/O, no network
calls, and no file system operations. The attack surface is essentially zero —
which is fitting, because the package does nothing.

Nevertheless, we take security seriously and will respond to all reports.
