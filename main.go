// package main

// import (
// 	"crypto/md5"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	"net/http"
// 	"strings"
// 	"time"
// 	"url_shortner/database"
// )

// type URL struct {
// 	Id           string    `json:"id"`
// 	Original_url string    `json:"original_url"`
// 	Short_url    string    `json:"short_url"`
// 	Created_At   time.Time `json:"created_at"`
// }

// func enableCORS(w http.ResponseWriter) {
// 	w.Header().Set("Access-Control-Allow-Origin", "*")
// 	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
// 	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
// }

// func getOriginalUrl(shortUrl string) (string, error) {
// 	result, err := database.FindByShortURL(shortUrl)

// 	if err == nil {
// 		var existing URL
// 		result.Decode(&existing)
// 		return existing.Original_url, err
// 	}

// 	return shortUrl, err
// }
// func generateUrl(original_url string) string {
// 	hasher := md5.New()
// 	hasher.Write([]byte(original_url)) // it converts string to byte slice

// 	data := hasher.Sum(nil)

// 	hash := hex.EncodeToString(data)
// 	fmt.Println("hashed short url : ", hash)

// 	shortUrl := hash[:8]
// 	return shortUrl
// }
// func createdEntryToDB(originalURL string) (string, error) {
// 	shortURL := generateUrl(originalURL)
// 	// 1. Check if URL already exists
// 	_, err := database.FindByShortURL(shortURL)

// 	if err == nil {
// 		fmt.Printf("\nentry present already...\n")
// 		return shortURL, nil
// 	}

// 	// 2. If not found → create new
// 	data := URL{
// 		Id:           shortURL,
// 		Original_url: originalURL,
// 		Short_url:    shortURL,
// 		Created_At:   time.Now(),
// 	}

// 	err = database.InsertURL(data)
// 	if err != nil {
// 		return "", err
// 	}

// 	return shortURL, nil
// }

// func root(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintln(w, "welcome at url shortner")
// }
// func generateShortUrl(w http.ResponseWriter, r *http.Request) {
// 	var data struct {
// 		URL string `json:"url"`
// 	}
// 	err := json.NewDecoder(r.Body).Decode(&data)
// 	if err != nil {
// 		http.Error(w, "invalid request body", http.StatusBadRequest)
// 		return
// 	}
// 	fmt.Println("url :", data.URL)
// 	fmt.Printf("\n")
// 	short, err := createdEntryToDB(data.URL)
// 	if err != nil {
// 		http.Error(w, "database error", http.StatusInternalServerError)
// 		return
// 	}
// 	fmt.Println("short url :", short)

// 	response := map[string]string{
// 		"shortUrl": short,
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(response) //header me set krke response send kr do

// }
// func redirect(w http.ResponseWriter, r *http.Request) {
// 	fmt.Println("calling redirect function")

// 	shortUrl := r.URL.Path[len("/redirect/"):]
// 	if shortUrl == "" {
// 		http.Error(w, "short url missing", http.StatusBadRequest)
// 		return
// 	}

// 	originalUrl, err := getOriginalUrl(shortUrl)
// 	if err != nil {
// 		http.Error(w, "url not found", http.StatusNotFound)
// 		return
// 	}

// 	// Ensure URL has protocol
// 	if !strings.HasPrefix(originalUrl, "http://") &&
// 		!strings.HasPrefix(originalUrl, "https://") {
// 		originalUrl = "https://" + originalUrl
// 	}

// 	http.Redirect(w, r, originalUrl, http.StatusFound)
// }

// func main() {
// 	database.ConnectMongo()

// 	//handler functions with api routes
// 	http.HandleFunc("/", root)
// 	http.HandleFunc("/shortUrl", generateShortUrl)
// 	http.HandleFunc("/redirect/", redirect)

// 	const Port = 4000
// 	fmt.Printf("Starting server at port %d...\n\n", Port)
// 	err := http.ListenAndServe(fmt.Sprintf(":%d", Port), nil)
// 	if err != nil {
// 		fmt.Println("Error on starting server:", err)
// 	}
// }

package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"url_shortner/database"
)

type URL struct {
	Id           string    `json:"id"`
	Original_url string    `json:"original_url"`
	Short_url    string    `json:"short_url"`
	Created_At   time.Time `json:"created_at"`
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func generateUrl(original_url string) string {
	hasher := md5.New()
	hasher.Write([]byte(original_url)) // it converts string to byte slice

	data := hasher.Sum(nil)

	hash := hex.EncodeToString(data)
	fmt.Println("hashed short url : ", hash)

	shortUrl := hash[:8]
	return shortUrl
}

func getOriginalUrl(shortUrl string) (string, error) {
	result, err := database.FindByShortURL(shortUrl)
	if err != nil {
		return "", err
	}

	var existing URL
	result.Decode(&existing)
	return existing.Original_url, nil
}

func createdEntryToDB(originalURL string) (string, error) {
	shortURL := generateUrl(originalURL)

	// check if already exists
	_, err := database.FindByShortURL(shortURL)
	if err == nil {
		return shortURL, nil
	}

	data := URL{
		Id:           shortURL,
		Original_url: originalURL,
		Short_url:    shortURL,
		Created_At:   time.Now(),
	}

	err = database.InsertURL(data)
	if err != nil {
		return "", err
	}

	return shortURL, nil
}

/* =======================
   HANDLERS
======================= */

func root(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		return
	}

	fmt.Fprintln(w, "Welcome to URL Shortener API")
}

func generateShortUrl(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	// Handle preflight
	if r.Method == http.MethodOptions {
		return
	}

	var data struct {
		URL string `json:"url"`
	}

	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	short, err := createdEntryToDB(data.URL)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"shortUrl": short,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func redirect(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if r.Method == http.MethodOptions {
		return
	}

	shortUrl := strings.TrimPrefix(r.URL.Path, "/redirect/")
	if shortUrl == "" {
		http.Error(w, "Short URL missing", http.StatusBadRequest)
		return
	}

	originalUrl, err := getOriginalUrl(shortUrl)
	if err != nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	if !strings.HasPrefix(originalUrl, "http://") &&
		!strings.HasPrefix(originalUrl, "https://") {
		originalUrl = "https://" + originalUrl
	}

	http.Redirect(w, r, originalUrl, http.StatusFound)
}

func main() {
	database.ConnectMongo()

	http.HandleFunc("/", root)
	http.HandleFunc("/shortUrl", generateShortUrl)
	http.HandleFunc("/redirect/", redirect)

	const PORT = 4000
	fmt.Printf("🚀 Server running on port %d\n", PORT)

	err := http.ListenAndServe(fmt.Sprintf(":%d", PORT), nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
