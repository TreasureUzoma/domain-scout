package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/likexian/whois"
	whoisparser "github.com/likexian/whois-parser"
)

// configs
const tld = "com"
const letters = "abcdefghijklmnopqrstuvwxyz"
const numbers = "0123456789"
const maxDefaultCount = 250000 // safety cap for automatic count

const maxRetries = 3
const retryDelay = 2 * time.Second

var seededRand *rand.Rand = rand.New(
	rand.NewSource(time.Now().UnixNano()))

func generateDomain(length int, includeNumbers bool) string {
	charset := letters
	if includeNumbers {
		charset += numbers
	}
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

// checkDomain performs a robust, tiered check with a retry mechanism.
func checkDomain(fqdn string) string {
	// Tier 1: DNS Check
	_, err := net.LookupHost(fqdn)
	if err == nil {
		return fmt.Sprintf("❌ %s: Taken (Has DNS Record)", fqdn)
	}

	// Tier 2: Resilient WHOIS Check
	var whoisRaw string
	var whoisErr error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		whoisRaw, whoisErr = whois.Whois(fqdn)
		if whoisErr == nil {
			break
		}
		if attempt < maxRetries {
			time.Sleep(retryDelay)
		}
	}

	if whoisErr != nil {
		if strings.Contains(whoisErr.Error(), "No match for") || strings.Contains(whoisErr.Error(), "not found") {
			return fmt.Sprintf("✅ %s: Available", fqdn)
		}
		return fmt.Sprintf("⚠️ %s: Error after %d attempts: %v", fqdn, maxRetries, whoisErr)
	}

	// Tier 3: Parse WHOIS response
	lowerWhoisRaw := strings.ToLower(whoisRaw)
	notFoundPhrases := []string{"not found", "no data found", "no match for", "is available", "no entries found"}
	for _, phrase := range notFoundPhrases {
		if strings.Contains(lowerWhoisRaw, phrase) {
			return fmt.Sprintf("✅ %s: Available", fqdn)
		}
	}

	result, err := whoisparser.Parse(whoisRaw)
	if err != nil {
		return fmt.Sprintf("⚠️ %s: Could not parse WHOIS record", fqdn)
	}

	if result.Domain.Name != "" {
		return fmt.Sprintf("❌ %s: Taken (Registered)", fqdn)
	}

	return fmt.Sprintf("✅ %s: Available", fqdn)
}

func worker(jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for domain := range jobs {
		results <- checkDomain(domain)
	}
}

func main() {
	// command line flags
	count := flag.Int("count", -1, "Number of domains to check. If not set, calculates all combinations up to a safe limit.")
	length := flag.Int("length", 10, "Length of the random domain name.")
	includeNumbers := flag.Bool("numbers", false, "Allow numbers (0-9) in domain generation.")
	workers := flag.Int("workers", 75, "Number of concurrent checks to run.")
	flag.Parse()

	runCount := *count
	countIsSet := *count != -1

	if !countIsSet {
		charsetSize := float64(len(letters))
		if *includeNumbers {
			charsetSize = float64(len(letters) + len(numbers))
		}
		totalCombinations := math.Pow(charsetSize, float64(*length))

		fmt.Printf("### Count flag not set. Calculating combinations for length %d... ###\n", *length)
		fmt.Printf("### Total possible combinations: %.0f ###\n", totalCombinations)

		if totalCombinations > maxDefaultCount {
			runCount = maxDefaultCount
			fmt.Printf("### Capping run at the safe limit of %d domains. ###\n", maxDefaultCount)
		} else {
			runCount = int(totalCombinations)
		}
	}

	if runCount == 0 {
		fmt.Printf("### Checking infinite domains of length %d with TLD '.%s' (Press Ctrl+C to stop) ###\n", *length, tld)
	} else {
		fmt.Printf("### Checking %d domains of length %d with TLD '.%s' ###\n", runCount, *length, tld)
	}
	fmt.Printf("### Using %d concurrent workers. ###\n\n", *workers)

	jobs := make(chan string, *workers)
	results := make(chan string)
	var wg sync.WaitGroup

	for w := 1; w <= *workers; w++ {
		wg.Add(1)
		go worker(jobs, results, &wg)
	}

	go func() {
		if runCount == 0 {
			for {
				jobs <- fmt.Sprintf("%s.%s", generateDomain(*length, *includeNumbers), tld)
			}
		} else {
			for i := 0; i < runCount; i++ {
				jobs <- fmt.Sprintf("%s.%s", generateDomain(*length, *includeNumbers), tld)
			}
			close(jobs)
		}
	}()

	var resultWg sync.WaitGroup
	if runCount > 0 {
		resultWg.Add(1)
		go func() {
			defer resultWg.Done()
			for i := 0; i < runCount; i++ {
				fmt.Println(<-results)
			}
		}()
	} else {
		go func() {
			for result := range results {
				fmt.Println(result)
			}
		}()
	}

	wg.Wait()
	close(results)
	resultWg.Wait()
}
