package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"modul12/app/model"
	"modul12/helper"
)

func main() {
	mode := flag.String("mode", "crowd", "mode pengujian: crowd | credits | swap")
	baseURL := flag.String("url", "http://localhost:3000", "base URL server backend")
	jwtSecret := flag.String("secret", "80deb7ec26fa6b775854a4972e7563306239730cf833437a6d7450e2f46c7625", "JWT secret key")
	flag.Parse()

	jwtMgr := helper.NewJWTManager(*jwtSecret, "modul-backend", 1*time.Hour)

	switch *mode {
	case "crowd":
		runCrowdTest(*baseURL, jwtMgr)
	case "credits":
		runCreditsTest(*baseURL, jwtMgr)
	case "swap":
		runSwapTest(*baseURL, jwtMgr)
	default:
		fmt.Printf("mode '%s' tidak dikenal\n", *mode)
		os.Exit(1)
	}
}

func fire(n int, job func(i int) string) map[string]int {
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan string, n)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int, out chan<- string) {
			defer wg.Done()
			<-start
			out <- job(i)
		}(i, results)
	}

	close(start)
	wg.Wait()
	close(results)

	tally := map[string]int{}
	for r := range results {
		tally[r]++
	}
	return tally
}

func getToken(jwtMgr *helper.JWTManager, id int, username string) string {
	u := model.User{
		ID:       id,
		Username: username,
		Role:     "user",
	}
	token, err := jwtMgr.GenerateAccess(u)
	if err != nil {
		panic(err)
	}
	return token
}

func runCrowdTest(baseURL string, jwtMgr *helper.JWTManager) {
	fmt.Println("60 mahasiswa berebut kelas IF399 secara serentak...")
	client := &http.Client{Timeout: 10 * time.Second}
	startTime := time.Now()

	tally := fire(60, func(i int) string {
		userID := i + 1
		username := fmt.Sprintf("mhs%03d", userID)
		token := getToken(jwtMgr, userID, username)

		req, _ := http.NewRequest("POST", baseURL+"/api/v1/courses/13/enroll", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return "ERR: " + err.Error()
		}
		defer resp.Body.Close()

		return resp.Status
	})

	elapsed := time.Since(startTime)
	fmt.Println("hasil request:")
	for status, count := range tally {
		fmt.Printf("  %-32s %d\n", status, count)
	}
	fmt.Printf("waktu total : %v\n", elapsed)
}

func runCreditsTest(baseURL string, jwtMgr *helper.JWTManager) {
	fmt.Println("10 mahasiswa mendaftar ke 12 kelas serentak (batas 24 SKS)...")
	client := &http.Client{Timeout: 10 * time.Second}
	startTime := time.Now()

	tally := fire(120, func(i int) string {
		userID := (i % 10) + 1
		courseID := (i / 10) + 1
		username := fmt.Sprintf("mhs%03d", userID)
		token := getToken(jwtMgr, userID, username)

		req, _ := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/courses/%d/enroll", baseURL, courseID), nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return "ERR: " + err.Error()
		}
		defer resp.Body.Close()
		return resp.Status
	})

	fmt.Println("hasil request:")
	for status, count := range tally {
		fmt.Printf("  %-32s %d\n", status, count)
	}
	fmt.Printf("waktu total : %v\n", time.Since(startTime))
}

func runSwapTest(baseURL string, jwtMgr *helper.JWTManager) {
	fmt.Println("20 pasang mahasiswa pindah kelas berlawanan arah...")
	client := &http.Client{Timeout: 10 * time.Second}
	startTime := time.Now()

	tally := fire(40, func(i int) string {
		userID := (i / 2) + 1
		username := fmt.Sprintf("mhs%03d", userID)
		token := getToken(jwtMgr, userID, username)

		fromID, toID := 1, 2
		if i%2 == 1 {
			fromID, toID = 2, 1
		}

		body, _ := json.Marshal(map[string]int{"from_course_id": fromID, "to_course_id": toID})
		req, _ := http.NewRequest("POST", baseURL+"/api/v1/enrollments/swap", bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return "ERR: " + err.Error()
		}
		defer resp.Body.Close()
		return resp.Status
	})

	fmt.Println("hasil request:")
	for status, count := range tally {
		fmt.Printf("  %-32s %d\n", status, count)
	}
	fmt.Printf("waktu total : %v\n", time.Since(startTime))
}