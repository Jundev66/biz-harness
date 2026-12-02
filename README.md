# biz-harness

Private AI Engineering Harness for **Antigravity**, **Claude Code**, and **OpenCode**.
Versioned, stack-aware, and built on **Hexagonal Architecture + DDD (CodelyTV)**, **SOLID**, and **Adversarial QA**.

## Quick Start

```bash
# Build single binary (no runtime dependencies)
go build -o bin/biz-harness ./cmd/biz-harness

# List available stacks and recommendations
biz-harness list

# Auto-detect stacks in target project and preview changes
biz-harness apply --project /path/to/repo --dry-run

# Apply specific stacks to all runtimes (Antigravity, Claude Code, OpenCode)
biz-harness apply --project /path/to/repo --stack node-express,redis,postgres,angular --target all

# Apply without polluting client git history
biz-harness apply --project /path/to/repo --stack go,postgres --exclude-git
```
