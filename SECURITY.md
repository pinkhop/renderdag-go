# Security Policy

## Supported Versions

`renderdag-go` is a pure-Go, zero-dependency library (`CGO_ENABLED=0`, standard library only). Security fixes are provided for the latest tagged release on the `main` branch.

| Version | Supported |
| --- | --- |
| Latest release | Yes |
| Older releases | No |


## Reporting a Vulnerability

Do not open a public GitHub issue for security vulnerabilities.

Instead, report potential issues privately using GitHub Security Advisories for [`pinkhop/renderdag-go`](https://github.com/pinkhop/renderdag-go/security/advisories/new). Include a brief description of the issue, the affected version or commit, a minimal reproduction (for example, an input sequence that triggers a panic, excessive memory allocation, or terminal escape-sequence injection defect), and any suggested fix if you have one.

We will acknowledge receipt and follow up as quickly as practical. Because `renderdag-go` accepts caller-supplied strings for node glyphs and message text, callers rendering untrusted text to a terminal are responsible for sanitizing control sequences in those inputs.
