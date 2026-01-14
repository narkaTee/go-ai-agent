# File Tools

## Overview

Three file operation tools (`read_file`, `write_file`, `list_files`) that enable Claude to interact with the filesystem. All file operations are strictly scoped to the agent's working directory with security validation to prevent directory traversal attacks. Tools implement a common interface for consistent registration, execution, and error handling.

## Key Constraints & Design Decisions

### Security Requirements

**CRITICAL: Directory Traversal Protection**
- All paths MUST be validated before any file operation
- Use `filepath.Clean()` to normalize paths and `filepath.Rel()` to verify paths stay within working directory
- Reject paths that resolve outside the working directory (e.g., `../../../etc/passwd`, `/etc/passwd`)
- Symbolic links are resolved and validated against the working directory boundary

**Implementation pattern**:
```go
fullPath := filepath.Join(workingDir, userProvidedPath)
fullPath = filepath.Clean(fullPath)
// Verify absPath is within absWorkingDir using filepath.Rel
// Reject if relPath starts with ".."
```

### Architectural Decisions

**Tool Interface Pattern**
- All tools implement `Tool` interface with: `Name()`, `Description()`, `InputSchema()`, `Execute()`
- Enables extensibility - new tools added by implementing the interface
- Registry pattern centralizes tool management and converts to Anthropic's `ToolParam` format

**Working Directory Scope**
- Working directory set once at tool construction (not per-call)
- All paths are relative to this directory
- No way for tools to escape this boundary

**File Permissions**
- New files: 0644 (rw-r--r--)
- New directories: 0755 (rwxr-xr-x)

## Usage

### read_file

Reads complete file contents as a string.

```json
{"path": "README.md"}
```

Returns the full file contents. Empty files return empty string (not an error).

**Common pitfall**: No size limits enforced - very large files are fully loaded into memory.

### write_file

Writes content to a file, creating parent directories automatically.

```json
{
  "path": "config/settings.json",
  "content": "{\"debug\": true}"
}
```

Returns: `Successfully wrote 16 bytes to config/settings.json`

**Behavior**: Overwrites existing files completely. Creates parent directories (`config/`) if they don't exist.

**Common pitfall**: No append mode - existing files are always replaced entirely.

### list_files

Lists files and directories with type and size information.

```json
{"path": "internal/tools"}
```

Returns:
```
Files in internal/tools:
- types.go (file, 345 bytes)
- registry.go (file, 1456 bytes)
- file_read.go (file, 2345 bytes)
```

Omitting `path` defaults to current directory (`.`). Includes hidden files. No recursion - only immediate children.

## Testing

**Success Criteria**:
1. Basic operations work: Read existing file, write new file, list directory
2. Parent directories created automatically when writing to nested paths
3. Security: Directory traversal attempts (`../../../etc/passwd`) are rejected with clear error
4. Security: Absolute paths outside working directory (`/etc/passwd`) are rejected
5. Error messages are actionable (e.g., "file not found" vs "path outside working directory")
6. Empty directories show "(empty directory)" message

**Key Test Scenarios**:

```bash
# 1. Write with nested path
> Create config/app.json with {"name": "app"}
# Expected: Success, config/ directory created

# 2. Security: Traversal attack
> Read ../../../etc/passwd
# Expected: Error "path is outside working directory"

# 3. Error handling
> Read nonexistent.txt
# Expected: Clear error about file not found

# 4. List empty directory
> Create emptydir/temp.txt, delete temp.txt, list emptydir
# Expected: Shows "(empty directory)"

# 5. Verify path validation in all three tools
> Try directory traversal in read_file, write_file, list_files
# Expected: All reject with same error message
```

**Security Testing Checklist**:
- `../../../etc/passwd` (relative traversal)
- `/etc/passwd` (absolute path)
- `./foo/../../../../../../etc/passwd` (complex traversal)
- Symlinks pointing outside working directory
