# codeowner

A CLI tool that scans source files for `CodeOwner:` annotations and generates [GitHub CODEOWNERS](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners) files.

## How it works

Add a `CodeOwner:` annotation inside any comment in your source files:

```python
# CodeOwner: @backend-team
```

```go
// CodeOwner: @backend-team
```

```html
<!-- CodeOwner: @frontend-team -->
```

Run `codeowner` and it prints a CODEOWNERS file to stdout:

```
src/api/handler.go @backend-team
web/index.html @frontend-team
```

The tool is **language-agnostic** — it searches for the annotation as plain text, so it works with any comment syntax. Binary files and files larger than 1 MB are automatically skipped.

Use `--verbose` to see which files were skipped and why. These messages go to stderr, so redirecting stdout still produces only CODEOWNERS rules:

```sh
codeowner --verbose . > CODEOWNERS
```

```text
skipping binary file: assets/logo.png
skipping large file (>1MB): generated/client.go
```

### Multiple owners

Multiple owners on a single line:

```python
# CodeOwner: @backend-team @sre-team
```

Or across separate lines:

```python
# CodeOwner: @backend-team
# CodeOwner: @sre-team
```

Both produce:

```
src/service.py @backend-team @sre-team
```

Duplicates are automatically deduplicated.

### Directory-level ownership

Create a `.codeowner` file in any directory to assign ownership to the entire directory:

```
# dirowner/.codeowner
@platform-team
```

This produces:

```
dirowner/** @platform-team
```

Use `--dirowner` to change the filename:

```sh
codeowner --dirowner OWNERS .
```

### Protecting the CODEOWNERS file

Use `--protect` to add a rule that protects the CODEOWNERS file itself:

```sh
codeowner --protect="@kevinrobayna @admin" .
```

This prepends a non-anchored `CODEOWNERS` rule at the top of the output so it matches regardless of where the file lives (`/`, `.github/`, `docs/`):

```
CODEOWNERS @kevinrobayna @admin

/Makefile @infra
/README.md @docs
...
```

### Custom prefix

Use `--prefix` to search for a different annotation:

```sh
codeowner --prefix "Owner:" .
```

This will match `Owner: @my-team` instead of the default `CodeOwner: @my-team` syntax.

### Annotation rules

- There **must** be a space between the prefix and the owner
  - Valid: `CodeOwner: @team`
  - Invalid: `CodeOwner:@team`
- Owners **must** start with `@`

## Install

### Homebrew

```sh
brew install kevinrobayna/tap/codeowner
```

### Go

```sh
go install github.com/kevin-robayna/codeowner/cmd/codeowner@latest
```

### Binary releases

Download a binary from the [releases page](https://github.com/kevinrobayna/codeowner/releases).

## Usage

```sh
# Scan current directory
codeowner

# Scan a specific path
codeowner ./src

# Use a custom prefix
codeowner --prefix "Owner:" .

# Use a custom directory ownership filename
codeowner --dirowner OWNERS .

# Protect the CODEOWNERS file itself
codeowner --protect="@admin @platform-team" .

# Print version
codeowner version
```

## Development

```sh
# Build
make build

# Run tests
make test

# Lint
make lint

# Clean build artifacts
make clean
```

## License

[MIT](LICENSE)
