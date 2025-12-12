# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |
| < 1.0   | :x:                |

## Reporting a Vulnerability

We take security vulnerabilities seriously. If you discover a security issue, please report it responsibly.

### How to Report

**Please do NOT open a public GitHub issue for security vulnerabilities.**

Instead, please send an email to: **security@paxeer.app**

Include the following information:

1. **Description**: A clear description of the vulnerability
2. **Impact**: What an attacker could achieve by exploiting this vulnerability
3. **Steps to Reproduce**: Detailed steps to reproduce the issue
4. **Affected Versions**: Which versions are affected
5. **Possible Fix**: If you have a suggested fix, please include it

### What to Expect

- **Acknowledgment**: We will acknowledge receipt of your report within 48 hours
- **Initial Assessment**: We will provide an initial assessment within 7 days
- **Resolution Timeline**: We aim to resolve critical vulnerabilities within 30 days
- **Credit**: We will credit security researchers who responsibly disclose vulnerabilities (unless you prefer to remain anonymous)

### Safe Harbor

We consider security research conducted in accordance with this policy to be:

- Authorized in accordance with the Computer Fraud and Abuse Act (CFAA)
- Exempt from the DMCA
- Lawful, helpful to the overall security of the project

We will not initiate or support legal action against researchers who:

- Make a good faith effort to avoid privacy violations, destruction of data, and interruption of services
- Only interact with accounts they own or have explicit permission to access
- Do not exploit vulnerabilities beyond what is necessary to confirm their existence

## Security Best Practices

When using System Manager:

1. **Environment Variables**: Never commit secrets to version control. Use environment variables or secret management tools.
2. **Network Security**: Run services behind a firewall and use TLS for all connections.
3. **Access Control**: Implement proper authentication and authorization.
4. **Updates**: Keep the application and its dependencies up to date.
5. **Monitoring**: Enable logging and monitoring to detect suspicious activity.

## Dependencies

We regularly scan dependencies for known vulnerabilities using:

- Dependabot
- `govulncheck`
- Snyk (for container images)
