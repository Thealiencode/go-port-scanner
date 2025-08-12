package main

import (
	"flag"
	"fmt"
	"net"
	"sync/atomic"
	"time"
)

func worker(host string, ports <-chan int, results chan<- int, timeout time.Duration, scanned *int32, total int) {
	for p := range ports {
		address := fmt.Sprintf("%s:%d", host, p)

		conn, err := net.DialTimeout("tcp", address, timeout)

		if err == nil {
			results <- p
			conn.Close()
		} else {
			results <- 0
		}

		//increment safely
		atomic.AddInt32(scanned, 1)

		//display progress
		scannedCount := atomic.LoadInt32(scanned)
		percent := float64(scannedCount) / float64(total) * 100

		fmt.Printf("\r\033[Kprogress: %d/%d ports scanned (%.1f%%)", scannedCount, total, percent)

	}
}

func main() {

	// CLI flags
	host := flag.String("host", "scanme.nmap.org", "Host to scan")
	startPort := flag.Int("start", 1, "Start Port")
	endPort := flag.Int("end", 1024, "End port")
	timeout := flag.Int("timeout", 1, "Timeout in seconds per Port")
	workers := flag.Int("workers", 100, "Number fo concurent workers")
	flag.Parse()

	ports := make(chan int, *workers)
	results := make(chan int)
	progress := make(chan int)

	startTime := time.Now()
	var scanned int32

	totalPorts := *endPort - *startPort + 1
	// start workers
	for i := 0; i < *workers; i++ {
		go worker(*host, ports, results, time.Duration(*timeout)*time.Second, &scanned, totalPorts)
	}

	// send ports to be scanned
	go func() {
		for p := *startPort; p <= *endPort; p++ {
			ports <- p
		}
		close(ports)
	}()

	//collect results
	openPorts := []int{}
	for i := *startPort; i <= *endPort; i++ {
		port := <-results
		if port != 0 {

			openPorts = append(openPorts, port)
		}
	}
	close(progress)

	elapsed := time.Since(startTime)
	//output results
	fmt.Println("\nOpen ports:")
	for _, port := range openPorts {
		fmt.Printf("%d\n", port)
	}

	fmt.Printf("scan complete in %s\n", elapsed)

}
