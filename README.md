# starterkit
Go Project StarterKit

## Configuration

The application uses **Viper** for configuration management, following the **12-factor app** pattern with the following precedence (highest to lowest):

1. **System environment variables** - Set via `export`, Docker, Kubernetes secrets, CI/CD, etc.
2. **.env file** - Local development configuration
3. **Default values** - Fallback values defined in code

This means you can override any .env file value by setting a system environment variable, which is useful for production deployments.

### Setting Up Environment Variables

1. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```

2. Edit `.env` with your desired values:
   ```
   PORT=8880
   HOST=localhost
   DEBUG=true
   ```

3. Run the application - it will automatically load the `.env` file

### Overriding with System Environment Variables

You can override any configuration without modifying the `.env` file:

```bash
# Override the PORT variable
PORT=9000 make run

# Or set it in your shell
export PORT=9000
make run
```

### Configuration Structure

The application uses a `Config` struct with the following fields:

```go
type Config struct {
    Port          int    // Server port (default: 8880)
    Host          string // Server host (default: localhost)
    Debug         bool   // Enable debug mode (default: false)
    EnableLogging bool   // Enable logging (default: true)
    
    // Database configuration
    DatabaseURL      string // Database connection string
    DatabasePoolSize int    // Database pool size (default: 10)
    
    // API configuration
    APITimeout   int // API timeout in seconds (default: 30)
    APIRateLimit int // API rate limit (default: 100)
}
```

### Example Usage

```go
func main() {
    // Load configuration from .env file and environment variables
    cfg, err := LoadConfig()
    if err != nil {
        log.Fatalf("Failed to load configuration: %v", err)
    }
    
    // Use the configuration
    server := &http.Server{
        Addr: fmt.Sprintf(":%d", cfg.Port),
    }
    
    log.Printf("Server starting on %s:%d\n", cfg.Host, cfg.Port)
}
```

### Validation

The configuration is automatically validated on load:
- Port must be between 1 and 65535
- Host cannot be empty
- Database pool size must be at least 1
- API timeout and rate limit cannot be negative

If validation fails, the application will exit with an error message describing the issue.

## Usage

The project includes a Makefile with several useful targets for development:

### Running the Application

- **`make run`** - Run the application directly using `go run main.go`
- **`make run-build`** - Build the application and then run the compiled binary

### Building

- **`make build`** - Compile the application into a binary named `starterkit`
- **`make clean`** - Remove the compiled binary

### Development

- **`make watch`** - Run the application with hot-reloading using `air` (requires air to be installed)
- **`make test`** - Run all tests with verbose output

### Module Management

- **`make init`** - Initialize the Go module (creates go.mod with the module name `github.com/gorecipes/starterkit`) and runs tidy
- **`make tidy`** - Clean up and organize Go module dependencies

### Example Workflow

```bash
# Initialize the project (first time setup)
make init

# Run the application during development
make run

# Or run with hot-reloading
make watch

# Build the production binary
make build

# Run tests
make test

# Clean up build artifacts
make clean