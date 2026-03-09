package bai2

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
)

const apiURL = "https://api.rawg.io/api/games?key=8e72501511c94229a0ce0cc29a148ad0&page_size=10"

type Game struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Released string  `json:"released"`
	Rating   float64 `json:"rating"`
}

type APIResponse struct {
	Count   int    `json:"count"`
	Results []Game `json:"results"`
}

type FetchResult struct {
	Data  *APIResponse
	Error error
}

func newHTTPClient() *http.Client {
	dialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: -1,
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp4", addr)
		},
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false,
		},
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: 10 * time.Second,
	}

	return &http.Client{
		Timeout:   15 * time.Second,
		Transport: transport,
	}
}

func fetchWithRetry(url string, maxRetry int) (*APIResponse, error) {
	client := newHTTPClient()

	for attempt := 1; attempt <= maxRetry; attempt++ {
		fmt.Printf("[Fetcher] Lan thu %d/%d...\n", attempt, maxRetry)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("loi tao request: %v", err)
		}

		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Connection", "close")

		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("[Fetcher] Lan %d that bai: %v\n", attempt, err)
			if attempt < maxRetry {
				time.Sleep(2 * time.Second)
				continue
			}
			return nil, fmt.Errorf("het so lan thu sau %d lan: %v", maxRetry, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("API tra ve status: %d", resp.StatusCode)
		}

		var apiResp APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			return nil, fmt.Errorf("loi parse JSON: %v", err)
		}

		return &apiResp, nil
	}

	return nil, fmt.Errorf("khong the ket noi sau %d lan thu", maxRetry)
}

func fetchGames(url string, resultChan chan<- FetchResult, doneChan chan<- bool) {
	fmt.Println("[Fetcher] Bat dau fetch du lieu...")
	data, err := fetchWithRetry(url, 3)
	if err != nil {
		resultChan <- FetchResult{Error: err}
	} else {
		resultChan <- FetchResult{Data: data}
	}
	doneChan <- true
}

func printGames(games []Game) {
	fmt.Println("\n------------------------------------------------------------")
	fmt.Printf("| %-4s | %-30s | %-12s | %-6s |\n", "ID", "Ten Game", "Ngay Ra Mat", "Rating")
	fmt.Println("------------------------------------------------------------")
	for _, g := range games {
		released := g.Released
		if released == "" {
			released = "N/A"
		}
		fmt.Printf("| %-4d | %-30s | %-12s | %-6.1f |\n",
			g.ID, truncate(g.Name, 30), released, g.Rating)
	}
	fmt.Println("------------------------------------------------------------")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func Run() {
	fmt.Println("\n========================================")
	fmt.Println("   BAI 2: FETCH API + CHANNELS         ")
	fmt.Println("========================================")

	resultChan := make(chan FetchResult, 1)
	doneChan := make(chan bool, 1)
	timeoutChan := time.After(60 * time.Second)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	go fetchGames(apiURL, resultChan, doneChan)

	fmt.Println("[Main] Dang cho du lieu tu API...")

	for {
		select {
		case result := <-resultChan:
			if result.Error != nil {
				fmt.Printf("[Error] %v\n", result.Error)
			} else {
				fmt.Printf("[Success] Nhan duoc %d games (tong cong: %d)\n",
					len(result.Data.Results), result.Data.Count)
				printGames(result.Data.Results)
			}

		case <-doneChan:
			fmt.Println("[Signal] Goroutine da hoan thanh, thoat vong lap.")
			return

		case t := <-ticker.C:
			fmt.Printf("[Ticker] Dang cho... (%s)\n", t.Format("15:04:05"))

		case <-timeoutChan:
			fmt.Println("[Timeout] Qua 60 giay, huy fetch!")
			return
		}
	}
}