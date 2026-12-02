# DEVOXXGENIE.md

## Project Guidelines

### Build Commands
These commands are defined in `mise.toml`
- **Build:** `mise run build`
- **Test:** `mise run test`
- **Single Test:** `mise run test --tests ClassName.methodName`
- **Clean:** `mise run clean`
- **Run:** `mise run`

### Code Style

- **Formatting:** Use IDE or checkstyle for formatting
- **Naming:**
  - Use camelCase for variables, methods, and fields
  - Use PascalCase for classes and interfaces
  - Use SCREAMING_SNAKE_CASE for constants
- **Documentation:** Use JavaDoc for documentation
- **Imports:** Organize imports and avoid wildcard imports
- **Exception Handling:** Prefer specific exceptions and document throws

### Project Tree

```
go-dm-api/
  db/
    migrations/
  api/
  cmd/
    argon_hasher/
  tmp/
  auth/
  utils/
  config/
    config.yml
  domain/
  ollama.md
  README.md
  DEVOXXGENIE.md

```
