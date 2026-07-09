# URL Shortener CLI

A simple Command Line Interface (CLI) built in Go (Golang) to shorten URLs and look them up. This project persists data locally using a JSON file and was built using only Go's standard library to practice core language concepts like structs, maps, pointers, and file I/O.

## Features

- Generate a random 5-character short code for any valid URL.
- Persist shortened URLs locally in a `links.json` file.
- Retrieve the original URL using the generated short code.

## Prerequisites

Make sure you have Go installed (version 1.20 or higher is recommended).

```bash
go version
```

## How to Run

1. Clone or navigate to the project directory:
   ```bash
   cd shortenerUrlCLI
   ```

2. Initialize the module (if you haven't already):
   ```bash
   go mod init shortenerUrlCLI
   ```

3. Run the project using the Go CLI.

### Shortening a URL

To shorten a URL, use the `-url` flag:
```bash
go run . -url https://github.com
```

**Output:**
```text
--- URL SHORTENER CLI ---
Original URL: https://github.com
Generated Code: xA89b
Saved successfully to links.json!
```

### Looking up a URL

To find the original URL, use the `-code` flag with the 5-character code generated previously:
```bash
go run . -code xA89b
```

**Output:**
```text
--- URL SHORTENER CLI ---
Original URL found: https://github.com
```

## Project Structure

- `main.go`: Handles CLI flags, user input, and the application's main execution flow.
- `shortener.go`: Contains the `URLShortener` struct, file persistence logic (Read/Write JSON), and the random code generator.
- `go.mod`: Go module management.
- `links.json`: Local database created automatically to store the URL mappings.