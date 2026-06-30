# Demo_VulnCode

> ⚠️ **WARNING**: This repository contains **intentionally vulnerable** code, created exclusively for **demonstration and testing** purposes of the [Drogonsec](https://github.com/filipi86/drogonsec) detection engines.
>
> **DO NOT** use this code in production. **DO NOT** deploy these services in publicly accessible environments without isolation (use containers, isolated VMs, or sandboxes).

## Purpose

This repository serves as a **testing playground** to validate the detection coverage of Drogonsec (SAST CLI) across multiple languages, simulating real-world vulnerabilities classified under the OWASP Top 10 and CWE.

Ideal for:
- Conference demos (Black Hat Arsenal, SecTOR, BSides)
- Regression testing of detection rules
- Testing the AI remediation feature (`--remediate`)

## Structure

```
Demo_VulnCode/
├── go-app/        # Go vulnerabilities (net/http, database/sql, os/exec)
├── node-app/       # JavaScript/Node.js vulnerabilities (Express)
├── python-app/     # Python vulnerabilities (Flask)
├── java-app/        # Java vulnerabilities (Spring-style)
└── php-app/         # Classic PHP vulnerabilities
```

## How to use with Drogonsec

```bash
git clone https://github.com/filipi86/Demo_VulnCode.git
cd Demo_VulnCode
drogonsec scan ./go-app --remediate
drogonsec scan ./node-app
drogonsec scan ./python-app
drogonsec scan ./java-app
drogonsec scan ./php-app
```

## Categories covered

| Category | CWE | OWASP |
|---|---|---|
| SQL Injection | CWE-89 | A03:2021 |
| Command Injection | CWE-78 | A03:2021 |
| Path Traversal | CWE-22 | A01:2021 |
| Hardcoded Secrets | CWE-798 | A07:2021 |
| Cross-Site Scripting (XSS) | CWE-79 | A03:2021 |
| Insecure Deserialization | CWE-502 | A08:2021 |
| SSRF | CWE-918 | A10:2021 |
| Weak Cryptography | CWE-327 | A02:2021 |
| Insecure Direct Object Reference | CWE-639 | A01:2021 |
| XML External Entity (XXE) | CWE-611 | A05:2021 |

## License

MIT — free to use for educational purposes and security tool testing.
