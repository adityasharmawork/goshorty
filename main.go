package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type URL struct {
	ID           string    `json:"id"`
	OriginalURL  string    `json:"original_url"`
	ShortURL     string    `json:"short_url"`
	CreationDate time.Time `json:"creation_date"`
}

/*
erkjghri -> URL Struct of this specific short URL

	erkjghri -> {
		ID: "erkjghri",
		OriginalURL: "https://www.google.com",
		ShortURL: "erkjghri",
		CreationDate: time.Now(),
	}
*/
var urlDB = make(map[string]URL)

func generateShortURL(OriginalURL string) string {
	hasher := md5.New()
	hasher.Write([]byte(OriginalURL)) // It converts the OriginalURL String to a byte slice
	fmt.Println("hasher:", hasher)

	data := hasher.Sum(nil)
	fmt.Println("Data:", data)

	hash := hex.EncodeToString(data)
	fmt.Println("Data after converting to String:", hash)

	return hash[:8]
}

func createURL(originalURL string) string {
	shortURL := generateShortURL(originalURL)
	id := shortURL // Use the Short URL as the ID for Simplicity

	urlDB[id] = URL{
		ID:           id,
		OriginalURL:  originalURL,
		ShortURL:     shortURL,
		CreationDate: time.Now(),
	}

	return shortURL
}

func getURL(id string) (URL, error) {
	url, ok := urlDB[id]
	if !ok {
		return URL{}, errors.New("URL not found")
	}

	return url, nil
}

func RootPageURL(w http.ResponseWriter, r *http.Request) {
	// fmt.Println("GET Request Received")
	fmt.Fprintf(w, "Hi from GoShorty!")
}

func ShortURLHandler(w http.ResponseWriter, r *http.Request) {
	// fmt.Fprintf(w, "Short URL Handler")
	var data struct {
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	shortURL_ := createURL(data.URL)

	// fmt.Fprintf(w, shortURL)

	response := struct {
		ShortURL string `json:"short_url"`
	}{ShortURL: shortURL_}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

}

func redirectURLHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/redirect/"):]
	url, err := getURL(id)
	if err != nil {
		fmt.Println("Error:", err)
		http.Error(w, "Invalid Request", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}

func main() {
	fmt.Println("Starting GoShorty - LESSSS GOOOOOO!!!!!!!")
	// OriginalURL := "https://www.google.com"
	// ShortURL := generateShortURL(OriginalURL)
	// fmt.Println("Short URL:", ShortURL)

	// Register the handler function to handle all requests to the root URL ("/")
	http.HandleFunc("/", RootPageURL)

	// Register the handler function to handle all requests to short URL ("/shorten")
	http.HandleFunc("/shorten", ShortURLHandler)

	// Register the handler function to handle all redirect requests to redirect URL ("/redirect/")
	http.HandleFunc("/redirect/", redirectURLHandler)

	// Start the HTTP Server on Port 3000
	fmt.Println("Starting HTTP Server on port: 3000")
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Error starting the Server:", err)
		return
	}

}
