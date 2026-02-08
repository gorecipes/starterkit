# starterkit
Go Project StarterKit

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