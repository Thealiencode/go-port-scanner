# Go Port Scanner

A simple, concurrent TCP port scanner written in Go.  
Scans a range of ports on a given host and reports which ones are open, with live progress updates.

---

## Features
- Concurrent scanning using goroutines
- Configurable start and end port range
- Adjustable number of workers
- Connection timeout setting
- Live progress display
- Cross-platform (Linux, macOS, Windows)

---

## Installation

Make sure you have [Go](https://golang.org/dl/) installed (version 1.18+ recommended).

```bash
git clone git@github.com:Thealiencode/go-port-scanner.git
cd go-port-scanner
go build -o portscanner main.go
```

---

## Usage

```bash
./portscanner -host example.com -start 1 -end 1024 -workers 100 -timeout 1
```

### Command-line Flags
| Flag       | Description                               | Default           |
|------------|-------------------------------------------|-------------------|
| `-host`    | Host to scan (IP or domain)               | `scanme.nmap.org` |
| `-start`   | Start port number                         | `1`               |
| `-end`     | End port number                           | `1024`            |
| `-workers` | Number of concurrent workers (goroutines) | `100`             |
| `-timeout` | Connection timeout in seconds             | `1`               |

---

## Example

```bash
./portscanner -host scanme.nmap.org -start 1 -end 1024 -workers 200 -timeout 1
```

Output:
```
Progress: 100.00%

Open ports:
22
80
```

---

## How It Works

1. **Workers**: The program creates a pool of goroutines (workers) that each take a port number from a channel and attempt a TCP connection.
2. **Channels**: Ports to scan are sent to a `ports` channel, and results are collected in a `results` channel.
3. **Progress Tracking**: An atomic counter tracks scanned ports and prints percentage progress.
4. **Final Output**: Once all ports are scanned, open ports are displayed.

---

## Architecture Diagram

```
            +-------------------------+
            |  Main Goroutine          |
            |--------------------------|
            | 1. Send port numbers to  |
            |    `ports` channel       |
            | 2. Collect results from  |
            |    `results` channel     |
            +-------------------------+
                       |
                       v
        +--------------+--------------+
        |                             |
   +----+----+                   +----+----+
   | Worker 1|                   | Worker 2|
   +----+----+                   +----+----+
        |                             |
        |  Receive port from `ports`  |
        v                             v
+-------+------+              +-------+------+
| Attempt TCP   |              | Attempt TCP  |
| connection    |              | connection   |
+-------+------+              +-------+------+
        |                             |
        v                             v
 Send result to `results`       Send result to `results`
        channel                        channel

... (more workers) ...
```

---

## Notes
- This is a basic scanner intended for learning purposes.  
- Always ensure you have permission before scanning a host — unauthorized scanning can be illegal.
- For large scans, you may need to increase timeouts or reduce worker count to avoid connection limits.

---

## License
MIT License
