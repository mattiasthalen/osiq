# osiq Configuration

This document describes all available configuration options for osiq.

## Configuration Sources

Configuration can be provided in multiple ways, in order of precedence:

1. Command-line flags
2. Environment variables (with prefix `OSIQ_`)
3. Configuration file (~/.config/osiq/config.yaml)
4. Default values

## Configuration Options

| Key | Type | Default | Environment Variable | Description |
|-----|------|---------|---------------------|-------------|
| `app.log_level` | string | `info` | `OSIQ_APP_LOG_LEVEL` | Logging level for the application (trace, debug, info, warn, error, fatal, panic). Used as console level if app.log.console_level is not set. |
| `app.log.console_level` | string | `` | `OSIQ_APP_LOG_CONSOLE_LEVEL` | Console log level (trace, debug, info, warn, error, fatal, panic). If empty, uses app.log_level. |
| `app.log.file_enabled` | bool | `false` | `OSIQ_APP_LOG_FILE_ENABLED` | Enable file logging to capture detailed logs |
| `app.log.file_path` | string | `./logs/osiq.log` | `OSIQ_APP_LOG_FILE_PATH` | Path to the log file (created with secure 0600 permissions) |
| `app.log.file_level` | string | `debug` | `OSIQ_APP_LOG_FILE_LEVEL` | File log level (trace, debug, info, warn, error, fatal, panic) |
| `app.log.color_enabled` | string | `auto` | `OSIQ_APP_LOG_COLOR_ENABLED` | Enable colored console output (auto, true, false). Auto detects TTY. |
| `app.log.file_max_size` | int | `100` | `OSIQ_APP_LOG_FILE_MAX_SIZE` | Maximum size in megabytes before log file is rotated |
| `app.log.file_max_backups` | int | `3` | `OSIQ_APP_LOG_FILE_MAX_BACKUPS` | Maximum number of old log files to retain |
| `app.log.file_max_age` | int | `28` | `OSIQ_APP_LOG_FILE_MAX_AGE` | Maximum number of days to retain old log files |
| `app.log.file_compress` | bool | `false` | `OSIQ_APP_LOG_FILE_COMPRESS` | Compress rotated log files with gzip |
| `app.log.sampling_enabled` | bool | `false` | `OSIQ_APP_LOG_SAMPLING_ENABLED` | Enable log sampling for high-volume scenarios |
| `app.log.sampling_initial` | int | `100` | `OSIQ_APP_LOG_SAMPLING_INITIAL` | Number of messages to log per second before sampling |
| `app.log.sampling_thereafter` | int | `100` | `OSIQ_APP_LOG_SAMPLING_THEREAFTER` | Number of messages to log thereafter per second |
| `app.output_format` | string | `text` | `OSIQ_APP_OUTPUT_FORMAT` | Output format: text (human-readable) or json (machine-readable) |
| `app.docs.output_format` | string | `markdown` | `OSIQ_APP_DOCS_OUTPUT_FORMAT` | Output format for documentation (markdown, yaml) |
| `app.docs.output_file` | string | `` | `OSIQ_APP_DOCS_OUTPUT_FILE` | Output file for documentation (defaults to stdout) |
| `app.check.fail_fast` | bool | `false` | `OSIQ_APP_CHECK_FAIL_FAST` | Stop on first failed check |
| `app.check.verbose` | bool | `false` | `OSIQ_APP_CHECK_VERBOSE` | Show verbose output including command details |
| `app.check.parallel` | bool | `true` | `OSIQ_APP_CHECK_PARALLEL` | Run checks within each category in parallel (disable with --parallel=false) |
| `app.check.category` | string | `` | `OSIQ_APP_CHECK_CATEGORY` | Filter to specific categories (comma-separated: environment,quality,architecture,security,dependencies,tests) |
| `app.check.timing` | bool | `true` | `OSIQ_APP_CHECK_TIMING` | Show duration for each check in the output |
| `app.generate.input` | string | `` | `OSIQ_APP_GENERATE_INPUT` | Path to the OSI semantic model (YAML or JSON) |
| `app.generate.output` | string | `` | `OSIQ_APP_GENERATE_OUTPUT` | Output .qvs path (empty writes to stdout) |
| `app.generate.strict` | bool | `true` | `OSIQ_APP_GENERATE_STRICT` | Exit non-zero if any metric is left untranslated |
| `app.ping.output_message` | string | `Pong` | `OSIQ_APP_PING_OUTPUT_MESSAGE` | Default message to display for the ping command |
| `app.ping.output_color` | string | `white` | `OSIQ_APP_PING_OUTPUT_COLOR` | Text color for ping command output (white, red, green, blue, cyan, yellow, magenta) |
| `app.ping.ui` | bool | `false` | `OSIQ_APP_PING_UI` | Enable interactive UI for the ping command |

## Example Configuration

### YAML Configuration File (config.yaml)

```yaml
app:
  # Logging level for the application (trace, debug, info, warn, error, fatal, panic). Used as console level if app.log.console_level is not set.
  log_level: debug

  # Output format: text (human-readable) or json (machine-readable)
  output_format: json

  check:
    # Stop on first failed check
    fail_fast: true

    # Show verbose output including command details
    verbose: true

    # Run checks within each category in parallel (disable with --parallel=false)
    parallel: false

    # Filter to specific categories (comma-separated: environment,quality,architecture,security,dependencies,tests)
    category: security,tests

    # Show duration for each check in the output
    timing: false

  docs:
    # Output format for documentation (markdown, yaml)
    output_format: yaml

    # Output file for documentation (defaults to stdout)
    output_file: /path/to/output.md

  generate:
    # Path to the OSI semantic model (YAML or JSON)
    input: model.osi.yaml

    # Output .qvs path (empty writes to stdout)
    output: app.qvs

    # Exit non-zero if any metric is left untranslated
    strict: true

  log:
    # Console log level (trace, debug, info, warn, error, fatal, panic). If empty, uses app.log_level.
    console_level: info

    # Enable file logging to capture detailed logs
    file_enabled: true

    # Path to the log file (created with secure 0600 permissions)
    file_path: /var/log/osiq/app.log

    # File log level (trace, debug, info, warn, error, fatal, panic)
    file_level: debug

    # Enable colored console output (auto, true, false). Auto detects TTY.
    color_enabled: true

    # Maximum size in megabytes before log file is rotated
    file_max_size: 100

    # Maximum number of old log files to retain
    file_max_backups: 3

    # Maximum number of days to retain old log files
    file_max_age: 28

    # Compress rotated log files with gzip
    file_compress: true

    # Enable log sampling for high-volume scenarios
    sampling_enabled: true

    # Number of messages to log per second before sampling
    sampling_initial: 100

    # Number of messages to log thereafter per second
    sampling_thereafter: 100

  ping:
    # Default message to display for the ping command
    output_message: Hello World!

    # Text color for ping command output (white, red, green, blue, cyan, yellow, magenta)
    output_color: green

    # Enable interactive UI for the ping command
    ui: true

```

### Environment Variables

```bash
# Logging level for the application (trace, debug, info, warn, error, fatal, panic). Used as console level if app.log.console_level is not set.
export OSIQ_APP_LOG_LEVEL=debug

# Console log level (trace, debug, info, warn, error, fatal, panic). If empty, uses app.log_level.
export OSIQ_APP_LOG_CONSOLE_LEVEL=info

# Enable file logging to capture detailed logs
export OSIQ_APP_LOG_FILE_ENABLED=true

# Path to the log file (created with secure 0600 permissions)
export OSIQ_APP_LOG_FILE_PATH=/var/log/osiq/app.log

# File log level (trace, debug, info, warn, error, fatal, panic)
export OSIQ_APP_LOG_FILE_LEVEL=debug

# Enable colored console output (auto, true, false). Auto detects TTY.
export OSIQ_APP_LOG_COLOR_ENABLED=true

# Maximum size in megabytes before log file is rotated
export OSIQ_APP_LOG_FILE_MAX_SIZE=100

# Maximum number of old log files to retain
export OSIQ_APP_LOG_FILE_MAX_BACKUPS=3

# Maximum number of days to retain old log files
export OSIQ_APP_LOG_FILE_MAX_AGE=28

# Compress rotated log files with gzip
export OSIQ_APP_LOG_FILE_COMPRESS=true

# Enable log sampling for high-volume scenarios
export OSIQ_APP_LOG_SAMPLING_ENABLED=true

# Number of messages to log per second before sampling
export OSIQ_APP_LOG_SAMPLING_INITIAL=100

# Number of messages to log thereafter per second
export OSIQ_APP_LOG_SAMPLING_THEREAFTER=100

# Output format: text (human-readable) or json (machine-readable)
export OSIQ_APP_OUTPUT_FORMAT=json

# Output format for documentation (markdown, yaml)
export OSIQ_APP_DOCS_OUTPUT_FORMAT=yaml

# Output file for documentation (defaults to stdout)
export OSIQ_APP_DOCS_OUTPUT_FILE=/path/to/output.md

# Stop on first failed check
export OSIQ_APP_CHECK_FAIL_FAST=true

# Show verbose output including command details
export OSIQ_APP_CHECK_VERBOSE=true

# Run checks within each category in parallel (disable with --parallel=false)
export OSIQ_APP_CHECK_PARALLEL=false

# Filter to specific categories (comma-separated: environment,quality,architecture,security,dependencies,tests)
export OSIQ_APP_CHECK_CATEGORY=security,tests

# Show duration for each check in the output
export OSIQ_APP_CHECK_TIMING=false

# Path to the OSI semantic model (YAML or JSON)
export OSIQ_APP_GENERATE_INPUT=model.osi.yaml

# Output .qvs path (empty writes to stdout)
export OSIQ_APP_GENERATE_OUTPUT=app.qvs

# Exit non-zero if any metric is left untranslated
export OSIQ_APP_GENERATE_STRICT=true

# Default message to display for the ping command
export OSIQ_APP_PING_OUTPUT_MESSAGE=Hello World!

# Text color for ping command output (white, red, green, blue, cyan, yellow, magenta)
export OSIQ_APP_PING_OUTPUT_COLOR=green

# Enable interactive UI for the ping command
export OSIQ_APP_PING_UI=true

```
