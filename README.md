# VISION

# 💡 DaaS (Directory-as-a-Service) — Project Vision

## 🧭 Core Concept

**DaaS** stands for **Directory-as-a-Service** — a tool that turns any directory into an isolated, smart development environment.  
When a user opens a terminal or executes a command inside a directory, the tool automatically detects if that directory (or any parent) contains a `.daas` config file and runs in “special mode”.

**Goal:**  
Each directory can declare its own isolated environment (language, tools, dependencies, hooks, containers), without polluting the global system.

---

## 🧩 Key Features and Concepts

### 1. Automatic Context Detection

- On any command execution (not just `cd`), the tool checks:
  - Current working directory
  - Whether `.daas` exists in this or parent directory  
- The state can be cached (e.g., in a small binary/protobuf file).

### 2. Before/After Hooks

- Allow scripts to run before or after each command.
- Useful for environment setup, dependency check, cleanup, etc.

### 3. Container Integration

- Each `.daas` config can define a Docker image.
- The tool can:
  - Wrap or override Docker entrypoints
  - Launch a container for the project automatically
  - Route commands to containers transparently

Example:

```yaml
image: golang:1.24
before_script: ["go mod tidy"]
after_script: ["go test ./..."]
```

### 4. Command Middleware

- DaaS acts as a middleware between the shell and user:
  - Intercepts commands
  - Can modify, redirect, or log them
  - Supports routing keywords like `parent` or `child` to specify execution scope.

Example:

```bash
daas parent run build
daas child exec npm start
```

### 5. Environment-Aware Commands

- Special command `envadd {cmd}` to:
  - Run a command inside the container
  - Automatically add it to the `Dockerfile`
  - Detect installation patterns (apt, pip, npm, etc.)

### 6. Export and Deployment

- Ability to export environments to portable Docker images.
- Example use case: deploy the same container used for local development.

### 7. Makefile & Fallback

- If a directory has a `Makefile`, DaaS can use it as a command runner.
- Example:
  - User types `run` → DaaS executes `make run`.

### 8. Language Presets

- Simplify setup with presets:
  ```bash
  daas init go 1.24
  daas init python 3.12
  ```

- Generates `.daas` config, Dockerfile, and starter structure.
- Supported languages (initially): Go, Python, Node.js, JavaScript.
- Later: PHP, React, etc.

### 9. Remote (SSH) Mode

- Simulated remote directories:
  - `~/login/servername` could transparently connect to an SSH server.
  - Local commands behave as if executed on remote.
  - Enables copying/moving files locally to remote like normal directories.

### 10. IDE and LSP Integration

- Long-term vision: IDEs (VSCode, IntelliJ, Vim) detect `.daas` and use interpreters/tools from inside the container.
- Enables a truly language-free host system (no Go/Python/Node locally).

### 11. File Containerization

- Explore “containerized filesystems” like Snap or AppImage.
- Each DaaS environment could have its own isolated FS snapshot.

### 12. Plugins & Extensibility

- Plugin system for adding new language/tool integrations.
- Community can create `daas-python`, `daas-php`, etc.

---

## 🧱 Technical Notes

- Implementation language: **Go**
- Config format: **YAML / JSON**
- State storage: possibly **protobuf binary**
- Hooks: run before/after each command
- Docker integration via:
  - Custom entrypoint wrapper
  - Generated `Dockerfile` if needed
- Possible use of `make`, `bash`, or custom shell wrappers for command flow

---

## 🧰 Example `.daas` File

```yaml
service: my-go-app
language: go
version: "1.24"
image: golang:1.24
before_script:
  - go mod tidy
after_script:
  - go test ./...
env:
  - GO111MODULE=on
routes:
  - build: parent
  - run: child
```

---

## 🧗 Growth Vision

| Stage | Description |
|-------|--------------|
| **MVP** | Directory-based config with pre/post scripts |
| **MVP+** | Docker integration (up/down/exec) |
| **V1.0** | Language presets + export |
| **V2.0** | SSH mode, remote dirs |
| **V3.0** | IDE/LSP integration |
| **V4.0** | Plugin ecosystem & sharing hub |

---

## 🔮 Naming & Identity

- **Main Name:** `DaaS`  
- **Full Form:** *Directory-as-a-Service*  
- **Config File:** `.daas`  
- **Command Line:** `daas <command>`

Example usage:

```bash
daas init go 1.24
daas up
daas run
```

---

## 💭 Motivation & Vision

- Keep global system clean — all dependencies inside project envs.  
- Run any project instantly with the correct toolchain.  
- Seamless integration with Docker, SSH, and IDEs.  
- Designed for real developers with real-world workflows.

> “Every directory becomes a service, not just a folder.”

---

## 🧩 Future Potential

- Automatic VSCode/IntelliJ debug config generation.  
- Template registry (like npm or Docker Hub for `.daas` configs).  
- Automatic dependency tracking.  
- Developer activity analytics (opt-in).  
- Cross-device environment sync.

---

## 🧠 Inspiration

- `direnv` — environment variables per directory  
- `devcontainers` — Docker-based IDEs  
- `snap` / `flatpak` — isolated app containers  
- `make` — build command abstraction  

Goal: unify all of these ideas into a **simple, CLI-first, developer-oriented tool.**

---

> 🧠 *"You don’t open a terminal — you enter an environment."*