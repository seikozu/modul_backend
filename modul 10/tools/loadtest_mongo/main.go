package main

import (
	"bytes"
	"fmt"
	"net/http"
	"sync"
)

func main() {
	url := "http://localhost:3000/api/v1/students/1/portfolio/projects"
	payload := `{"title":"Project Uji Beban","technologies":["Go","MongoDB"],"link":"https://github.com","year":2026}`

	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan int, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start // Gerbang serentak

			req, _ := http.NewRequest("POST", url, bytes.NewBufferString(payload))
			req.Header.Set("Content-Type", "application/json")

			res, err := http.DefaultClient.Do(req)
			if err != nil {
				results <- 500
				return
			}
			defer res.Body.Close()
			results <- res.StatusCode
		}()
	}

	close(start) // Buka gerbang
	wg.Wait()
	close(results)

	tally := map[int]int{}
	for r := range results {
		tally[r]++
	}

	fmt.Println("\n=== HASIL UJI BEBAN CONCURRENCY (BATAS 20 PROYEK) ===")
	for status, count := range tally {
		fmt.Printf("HTTP Status %d : %d request\n", status, count)
	}
}