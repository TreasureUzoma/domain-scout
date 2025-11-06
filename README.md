# Domain Scout

Domain Scout is a powerful and efficient command-line tool written in Go for checking the availability of randomly generated domain names. It performs multi-tiered checks including DNS lookups and robust WHOIS queries with a retry mechanism, making it ideal for finding available domains quickly.

## Features

- **Random Domain Generation**: Generates random domain names of specified lengths, with an option to include numbers.
- **Multi-Tiered Availability Check**:
  - **DNS Lookup**: Quickly identifies domains that already have active DNS records.
  - **Resilient WHOIS Check**: Performs WHOIS queries with a built-in retry mechanism to handle transient network issues.
  - **WHOIS Parsing**: Analyzes WHOIS responses to accurately determine domain availability, even for complex or non-standard responses.
- **Concurrency**: Utilizes Go's concurrency model to check multiple domains simultaneously using a configurable number of workers.
- **Configurable Parameters**: Customize domain length, inclusion of numbers, number of domains to check, and worker count via command-line flags.
- **Safety Cap**: Automatically limits the number of checked domains to prevent excessive resource usage when checking all combinations of shorter lengths.

## Stacks / Technologies

| Technology                         | Description                                                                 | Link                                                                                 |
| :--------------------------------- | :-------------------------------------------------------------------------- | :----------------------------------------------------------------------------------- |
| **Go**                             | The primary language for the application.                                   | [https://golang.org/](https://golang.org/)                                           |
| `net`                              | Go's standard library for network I/O, used for DNS lookups.                | [https://pkg.go.dev/net](https://pkg.go.dev/net)                                     |
| `sync`                             | Go's standard library for synchronization primitives, used for concurrency. | [https://pkg.go.dev/sync](https://pkg.go.dev/sync)                                   |
| `flag`                             | Go's standard library for parsing command-line flags.                       | [https://pkg.go.dev/flag](https://pkg.go.dev/flag)                                   |
| `github.com/likexian/whois`        | A robust Go library for performing WHOIS queries.                           | [https://github.com/likexian/whois](https://github.com/likexian/whois)               |
| `github.com/likexian/whois-parser` | A Go library for parsing WHOIS responses.                                   | [https://github.com/likexian/whois-parser](https://github.com/likexian/whois-parser) |

## Installation

To get started with Domain Scout, ensure you have Go installed on your system.

1.  **Clone the repository (if applicable):**
    If this project were in a GitHub repository, you would clone it first:

    ```bash
    git clone https://github.com/treasureuzoma/domain-scout.git
    cd domain-scout
    ```

2.  **Build the executable:**
    Navigate to the directory containing `main.go` and run:

    ```bash
    go build -o domain-scout
    ```

    This will create an executable file named `domain-scout` in the current directory.

3.  **Run directly (without building):**
    You can also run the tool directly using `go run`:
    ```bash
    go run main.go [flags]
    ```

## Usage

Run the `domain-scout` executable with various command-line flags to customize its behavior.

```bash
./domain-scout [flags]
```

**Available Flags:**

- `-count <number>`: Number of domains to check. If not set, it calculates all possible combinations up to a safety limit (default: 250,000). Set to `0` for infinite checking (Press `Ctrl+C` to stop).
  - _Default:_ `-1` (auto-calculate or cap)
- `-length <number>`: Length of the random domain name to generate.
  - _Default:_ `10`
- `-numbers`: Include numbers (0-9) in domain generation.
  - _Default:_ `false` (only letters a-z)
- `-workers <number>`: Number of concurrent checks to run.
  - _Default:_ `75`

**Examples:**

1.  **Check 50,000 domains of length 8, using only letters:**

    ```bash
    ./domain-scout -count 50000 -length 8
    ```

2.  **Check 10,000 domains of length 6, including numbers, with 100 workers:**

    ```bash
    ./domain-scout -count 10000 -length 6 -numbers -workers 100
    ```

3.  **Check an infinite number of domains of length 7, including numbers (Ctrl+C to stop):**

    ```bash
    ./domain-scout -count 0 -length 7 -numbers
    ```

4.  **Check domains of length 5, automatically capped if combinations exceed the safety limit:**
    ```bash
    ./domain-scout -length 5
    ```

## Contributing

Contributions are welcome! If you have suggestions for improvements, bug fixes, or new features, please feel free to:

1.  **Fork the repository.**
2.  **Create a new branch** for your feature or bug fix (`git checkout -b feature/your-feature-name`).
3.  **Make your changes.**
4.  **Commit your changes** with a clear and descriptive commit message.
5.  **Push your branch** to your forked repository.
6.  **Open a Pull Request** to the `main` branch of the original repository.

Please ensure your code adheres to Go best practices and includes appropriate tests if applicable.

---

[![Readme was generated by Readmit](https://img.shields.io/badge/Readme%20was%20generated%20by-Readmit-brightred)](https://readmit.vercel.app)
