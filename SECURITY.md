# Security Policy

## Supported versions

Security fixes go into the latest release only. Please update to the newest version before you report an issue.

| Version         | Supported |
| --------------- | --------- |
| latest (1.6.x)  | ✅        |
| older than 1.6  | ❌        |

## Reporting a vulnerability

**Please do not report security vulnerabilities in public issues, discussions or pull requests.**

Report privately to Sownix21 through the repository’s Security tab when private reporting is enabled.

Please include:

- the xS-UI version (and how it is installed: script, Docker, or binary)
- the affected component (admin panel, API / API v2, subscription server, or something else)
- steps to reproduce, or a proof of concept
- the impact you see, and whether it needs a logged-in admin

## What to expect

- Once the issue is confirmed, a fix is released as soon as possible and credited in the release notes, unless you prefer to stay anonymous.
- Please give a reasonable time for a fix to ship before you disclose the issue publicly.

## Scope

In scope: the xS-UI panel, its API, the subscription server, and the installer and scripts in this repository, including the Vue application in `frontend/`.

Out of scope:

- vulnerabilities in sing-box itself; report those to [SagerNet/sing-box](https://github.com/SagerNet/sing-box)
- the default `admin`/`admin` login on a fresh install (it is meant to be changed during setup)
- the panel being served over plain HTTP when TLS has not been configured
- problems that require an attacker who already has an admin session or API token, unless they lead to code execution or file access on the host
