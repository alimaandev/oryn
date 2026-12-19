# Security Policy

Oryn is a local-first Windows desktop app. It has no accounts, no telemetry, no update service and makes no background network calls — so the attack surface is deliberately small. Even so, we take security reports seriously.

## Supported versions

| Version | Supported |
| --- | --- |
| 0.1.x (latest release) | Yes |
| Anything older | No — please update to the latest release |

Security fixes are shipped in the latest release only. Only the latest published release assets (`oryn.exe`, `oryn-windows-x64.zip`, `SHA256SUMS.txt`) are maintained.

## Reporting a vulnerability

**Please do not open a public issue for security problems.**

1. Open the repository's **Security** tab and choose **Report a vulnerability** to send a private report to the maintainer. If that option is unavailable, contact the maintainer [@alimaandev](https://github.com/alimaandev) privately via GitHub.
2. Include:
   - A description of the issue and its impact
   - Steps to reproduce, or a proof-of-concept
   - Affected version of Oryn and Windows (and WebView2 runtime version if relevant)
   - Any suggested fix or mitigation
3. You can expect an initial acknowledgement within a few days. This is a volunteer project, so please allow reasonable time for a fix and coordinated disclosure.

Please give the maintainer a chance to release a fix before publishing details. We will credit reporters in the release notes unless you ask to stay anonymous.

## Scope

**In scope**

- The Oryn application code in this repository (`cmd/`, `internal/`, `frontend/`, `site/install.ps1`)
- Release assets published under [Releases](https://github.com/alimaandev/oryn/releases)
- The landing page and installer script at `https://alimaandev.github.io/oryn/`
- Vulnerabilities that allow code execution, privilege escalation, persistent local tampering (for example, crafted `oryn.db` input, unsafe command-line handling in the launcher or single-instance pipe, WebView navigation escaping the embedded local assets), or data exposure beyond what the user can already access locally

**Out of scope**

- Issues that require an attacker to already have local code execution or physical access to the machine
- Missing hardening that has no realistic impact (for example, no code signing yet — the project is unsigned and says so)
- Outdated Microsoft Edge WebView2 runtimes, Windows itself, or third-party media players
- The MIT-licensed fonts and other third-party components (report those upstream)
- Social engineering, phishing or denial-of-service against GitHub infrastructure
- Feature requests or "the app does not have X yet" reports (see the README limitations)

## Safe harbor

We will not pursue or support legal action against researchers who:

- Make a good-faith effort to avoid privacy violations, data destruction and interruption of other users' systems
- Only interact with their own accounts or local installations
- Report findings privately and give reasonable time to fix them before public disclosure
- Do not exploit a finding beyond what is needed to demonstrate it

## Release integrity

Each release includes `SHA256SUMS.txt`. After downloading, verify the checksum on Windows:

```powershell
Get-FileHash .\oryn.exe -Algorithm SHA256
Get-Content .\SHA256SUMS.txt
```

The values must match. If they do not, do not run the file — delete it and report the discrepancy by opening a private vulnerability report.
