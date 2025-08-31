package main

import (
	"fmt"
	"net/http"
	"time"
)

// Example showing how to use dummy-responder for testing HTTP clients
func main() {
	// Test basic connectivity
	testBasicRequest()

	// Test error handling
	testErrorHandling()

	// Test timeout handling
	testTimeoutHandling()

	// Test failure scenarios
	testFailureScenarios()
}

func testBasicRequest() {
	fmt.Println("🔍 Testing basic request...")

	resp, err := http.Get("http://localhost:8080/?message=Hello%20from%20Go")
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("✅ Response: %d %s\n", resp.StatusCode, resp.Status)
	fmt.Println()
}

func testErrorHandling() {
	fmt.Println("🔍 Testing error handling...")

	resp, err := http.Get("http://localhost:8080/?responseCode=404")
	if err != nil {
		fmt.Printf("❌ Network error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		fmt.Printf("✅ 404 error handled correctly\n")
	} else {
		fmt.Printf("❌ Expected 404, got %d\n", resp.StatusCode)
	}
	fmt.Println()
}

func testTimeoutHandling() {
	fmt.Println("🔍 Testing timeout handling...")

	client := &http.Client{
		Timeout: 1 * time.Second,
	}

	start := time.Now()
	resp, err := client.Get("http://localhost:8080/?responseTime=2s")
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("✅ Request timed out after %v (expected)\n", duration)
	} else {
		resp.Body.Close()
		fmt.Printf("❌ Request succeeded, expected timeout\n")
	}
	fmt.Println()
}

func testFailureScenarios() {
	fmt.Println("🔍 Testing failure scenarios (30% failure rate)...")

	successCount := 0
	totalRequests := 10

	for i := 0; i < totalRequests; i++ {
		resp, err := http.Get("http://localhost:8080/?failureRate=0.3")
		if err != nil {
			fmt.Printf("❌ Request %d: Network error\n", i+1)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			successCount++
			fmt.Printf("✅ Request %d: Success (%d)\n", i+1, resp.StatusCode)
		} else {
			fmt.Printf("❌ Request %d: Failed (%d)\n", i+1, resp.StatusCode)
		}
	}

	successRate := float64(successCount) / float64(totalRequests)
	fmt.Printf("📊 Success rate: %.1f%% (%d/%d)\n", successRate*100, successCount, totalRequests)
	fmt.Println()
}
