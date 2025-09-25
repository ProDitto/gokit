# Goship Security Guide

This document outlines security considerations and best practices for developers building services with the Goship framework.

## 1. Configuration and Secrets Management

**Do not commit secrets to version control.**

Goship's configuration loader (`viper`) supports environment variables, which is the recommended way to supply sensitive information like JWT secrets, API keys, or database credentials.

- **Recommendation:** Use environment variables (e.g., `GOSHIP_JWT_SECRET`) for all secrets.
- **Risk:** Committing secrets to Git repositories can lead to unauthorized access if the repository is compromised or made public.

## 2. JWT Authentication

The `auth` package provides JWT-based authentication.

- **Secret Strength:** The HS256 algorithm's security relies entirely on the secrecy and strength of your secret key. Use a long, high-entropy secret generated from a cryptographically secure random source.
- **Token Time-to-Live (TTL):** Configure a reasonably short TTL for your tokens (e.g., 15 minutes to 1 hour) to limit the window of opportunity for a compromised token to be used. Implement a refresh token flow for longer user sessions.
- **Transport Security:** Always transmit JWTs over HTTPS to prevent man-in-the-middle attacks.

## 3. Pprof Debugging Endpoints

The `pprof` package can expose sensitive runtime information about your application.

- **Disable in Production:** By default, pprof should be disabled in production environments (`PPROF_ENABLED=false`).
- **Protect When Enabled:** If you must enable pprof in a sensitive environment, **always** use the built-in protection mechanisms.
    - **IP Whitelisting:** The strongest option. Restrict access to a small set of trusted IP addresses (e.g., an internal VPN or bastion host).
    - **Basic Auth / API Key:** Provide an additional layer of security, but do not rely on them as the sole protection mechanism. Use strong, unique credentials.
- **Risk:** An unprotected pprof endpoint can leak source code paths, memory contents, and performance data, and can be used to mount denial-of-service attacks by triggering expensive profiling operations.

## 4. Logging

Goship uses structured logging (`zap`), which helps with observability. However, developers are responsible for what they log.

- **Avoid Logging Secrets:** Be careful not to log sensitive information such as passwords, API keys, session tokens, or personally identifiable information (PII).
- **Review Logged Data:** Periodically review your application's logs to ensure no sensitive data is being inadvertently exposed.

## 5. Panic Recovery

The `Recoverer` middleware prevents a panic in a single HTTP handler from crashing the entire service.

- **Panics are Bugs:** While the recoverer provides resilience, a panic always indicates a bug in the code. It should be logged, investigated, and fixed. Do not rely on the recoverer as a substitute for robust error handling.

## 6. Dependency Management

Keep your dependencies up to date to patch known vulnerabilities. Regularly run `go list -m -json all | go-vulncheck-cmd` or use automated tools like GitHub's Dependabot to scan for vulnerabilities in your project's dependencies.

