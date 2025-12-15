# Architecture: Forked MTProto Telegram Proxy

## 1. Purpose of This Document

This document describes the **system architecture** of the forked MTProto Telegram Proxy. It explains the major components, their responsibilities, interaction flows, and deployment topology. The goal is to provide a clear technical reference for developers, maintainers, and contributors.

This architecture aligns with the use cases defined in `use-case.md` and emphasizes deployability, obfuscation, and operational security.

---

## 2. High-Level Architecture Overview

At a high level, the system consists of four main layers:

1. **User Interaction Layer** – Menu-driven installer and management interface
2. **Control & Configuration Layer** – Configuration generation and validation
3. **Proxy Core Layer** – Forked MTProto proxy with obfuscation and hardening
4. **System Integration Layer** – OS services, firewall, networking, and TLS

```
+-----------------------------+
|  User / Administrator       |
+-------------+---------------+
              |
              v
+-----------------------------+
|  Installer & Management UI  |
|  (Menu-based Shell Script)  |
+-------------+---------------+
              |
              v
+-----------------------------+
|  Configuration Engine       |
|  (Templates & Validation)   |
+-------------+---------------+
              |
              v
+-----------------------------+
|  MTProto Proxy Core         |
|  + Obfuscation / FakeTLS    |
|  + Encryption Hardening     |
+-------------+---------------+
              |
              v
+-----------------------------+
|  OS / Network / TLS Layer   |
+-----------------------------+
```

---

## 3. Component Breakdown

### 3.1 Installer & Management Layer

**Responsibilities**

* OS and architecture detection
* Dependency installation
* Interactive menu presentation
* Lifecycle management (install, update, uninstall)

**Implementation Options**

* **Primary (Recommended): Go-based CLI application**

  * Single static binary
  * Cross-compiled for Linux distributions
  * Structured command and menu handling
  * Easier validation, error handling, and maintainability
* **Secondary (Bootstrap Only): Minimal shell script**

  * Used only to fetch and execute the Go binary
  * Avoids complex logic in Bash

**Key Design Principles**

* Idempotent execution
* Safe re-runs
* Clear rollback paths on failure
* Minimize shell scripting to OS bootstrapping only

---

### 3.2 Configuration Engine

**Responsibilities**

* Collect user input
* Validate and sanitize values
* Generate proxy configuration files
* Manage secrets securely

**Inputs**

* User-provided parameters (ports, secrets, domain)
* Auto-detected system values (IP, interfaces)

**Outputs**

* MTProto proxy config files
* Obfuscation and FakeTLS settings
* TLS and domain-related configuration

**Design Notes**

* Use template-based configuration generation
* Avoid hardcoding values
* Separate sensitive data from logs

---

### 3.3 MTProto Proxy Core (Forked)

**Responsibilities**

* Handle MTProto traffic
* Authenticate using shared secrets
* Relay traffic to Telegram servers
* Apply obfuscation and encryption hardening

**Enhancements Over Official Proxy**

* FakeTLS handshake support
* Protocol camouflage (HTTPS-like behavior)
* Traffic padding and jitter
* Reduced fingerprint stability

**Constraints**

* Must remain protocol-compatible with Telegram clients
* No modification to Telegram client software required

---

### 3.4 Obfuscation & FakeTLS Module

**Responsibilities**

* Modify traffic patterns to evade DPI
* Wrap MTProto traffic in FakeTLS-like sessions
* Randomize observable characteristics

**Techniques**

* TLS-like ClientHello/ServerHello
* Configurable padding and packet sizing
* Timing obfuscation

**Configuration**

* Enabled or disabled via installer menu
* Mode selection (basic, aggressive, custom)

---

### 3.5 Encryption Hardening Module

**Responsibilities**

* Strengthen cryptographic operations
* Reduce attack surface
* Prevent downgrade and replay attacks

**Examples**

* Strict cipher enforcement
* Secure key handling
* Memory zeroization where applicable

---

### 3.6 Domain Fronting & TLS Layer

**Responsibilities**

* Present proxy as a legitimate HTTPS service
* Handle TLS termination if enabled
* Support domain-based camouflage

**Components**

* TLS certificates (Let’s Encrypt or custom)
* Optional reverse proxy or CDN compatibility

**Notes**

* Domain fronting availability depends on upstream providers
* Design must allow graceful fallback if unsupported

---

### 3.7 System Integration Layer

**Responsibilities**

* Service supervision
* Network configuration
* Firewall rules
* Logging and monitoring

**Components**

* systemd service units
* iptables / nftables rules
* Log rotation policies

---

## 4. Data Flow

### 4.1 Installation Flow

1. User executes installer
2. OS detection and dependency resolution
3. User input collection
4. Configuration generation
5. Proxy build and deployment
6. Service startup and verification

---

### 4.2 Runtime Traffic Flow

```
Telegram Client
      |
      v
[ Obfuscated / FakeTLS Layer ]
      |
      v
[ MTProto Proxy Core ]
      |
      v
Telegram Infrastructure
```

---

## 5. Deployment Models

### 5.1 Native Deployment

* Proxy runs directly on host OS
* Managed via systemd
* Minimal overhead

### 5.2 Containerized Deployment (Optional)

* Proxy runs inside Docker or similar runtime
* Installer manages container lifecycle
* Improved isolation at cost of complexity

---

## 6. Security Architecture Considerations

* No plaintext secrets in logs
* Least-privilege execution
* Hardened defaults
* Minimal exposed ports
* Defense against fingerprinting and traffic correlation

---

## 7. Extensibility and Maintainability

**Design Goals**

* Modular components with clear interfaces
* Strong typing and structured configuration handling
* Predictable error handling and logging

**Language Choice Rationale**

* **Go (Golang) is recommended as the primary implementation language** for the installer, configuration engine, and management tooling:

  * Eliminates over-reliance on complex Bash scripts
  * Produces a single portable binary
  * Simplifies concurrency, networking, and OS interactions
  * Improves long-term maintainability and contributor onboarding

**Shell Script Usage Policy**

* Shell scripts should be limited to:

  * Initial environment bootstrap
  * Package manager invocation
  * Binary download and execution

**Future Extensions**

* Web-based management UI (built on the same Go codebase)
* Multi-instance proxy orchestration
* Automated updates and secret rotation

---

## 8. Risks and Constraints

* ISP behavior may evolve over time
* Domain fronting restrictions vary by provider
* Obfuscation must balance performance and stealth

---

## 9. Summary

This architecture provides a modular, secure, and extensible foundation for a forked MTProto Telegram Proxy focused on ease of deployment and resistance to detection. It is designed to evolve as censorship and detection techniques change, while maintaining compatibility with Telegram clients.

---

**Document Role**
This file serves as the authoritative architectural reference for the repository and should be kept in sync with implementation changes.

