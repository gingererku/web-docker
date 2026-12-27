package main

import (
	"log"
	"os"
	"strings"
)

var banners map[string][]string

func loadBanners() {
	banners = make(map[string][]string)
	bannerNames := []string{"standard", "shadow", "thinkertoy"}

	for _, name := range bannerNames {
		fileName := name + ".txt"

		data, err := os.ReadFile(fileName)
		if err != nil {
			log.Fatalf("Error loading banner '%s': %v", fileName, err)
		}

		cleaned := strings.ReplaceAll(string(data), "\r", "")
		bannerData := strings.Split(cleaned, "\n")

		banners[name] = bannerData
	}
}
