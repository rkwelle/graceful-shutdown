package main

import (
	"fmt"
	"net/http"
	"time"
)

func getHome() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// time.Sleep(10 * time.Second)
		// go workInBackground()
		wg.Add(1)
		go func() {
			defer wg.Done()
			workInBackground()
		}()
		w.Write([]byte("Home reached\n"))
	})
}

func workInBackground() {
	fmt.Println("Starting background work...")
	time.Sleep(10 * time.Second)
	fmt.Println("Background work completed.")
}
