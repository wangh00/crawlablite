# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 0.6.x   | :white_check_mark: |
| 0.5.x   | :white_check_mark: |
| < 0.5   | :x:                |

## Reporting a Vulnerability

If you encounter a security vulnerability, please submit an issue with tag "security" and highlight the reasons and impact of the security vulnerability.


## Crawlablite 0.2.15 credential boundary

Opaque API credentials are stored as hashes, expire, and are independently revocable. API access remains bounded by current account permissions and optional crawler IDs. Persisted legacy JWT credentials migrate to a 90-day compatibility window; identical old JWT/session values cannot be distinguished and revoke together. Previously deleted/untracked legacy JWTs require an explicitly authorized signing-key rotation for global invalidation. Retained revoked legacy rows are tombstones and must not be physically deleted. This upgrade does not rotate the signing key, change existing passwords, add TLS, or sandbox arbitrary crawler code. Use HTTPS across untrusted networks.
