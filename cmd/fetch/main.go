package main

import (
	"context"
	"flag"
	"log"
	"time"

	"ixuangu/internal/history"
)

func main() {
	code := flag.String("code", "", "six-digit A-share code")
	start := flag.String("start", "", "start date (YYYY-MM-DD)")
	end := flag.String("end", "", "end date (YYYY-MM-DD)")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	n, err := Run(ctx, history.AdataSource{}, "data", *code, *start, *end)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("fetched %d bars", n)
}
