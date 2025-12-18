package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"url_shortner/database"
)

type URL struct {
	Id           string    `json:"id"`
	Original_url string    `json:"original_url"`
	Short_url    string    `json:"short_url"`
	Created_At   time.Time `json:"created_at"`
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
func createdEntryToDB(originalURL string) (string, error) {
	shortURL := generateUrl(originalURL)
	// 1. Check if URL already exists
	_, err := database.FindByShortURL(shortURL)

	if err == nil {
		return shortURL, nil
	}

	// 2. If not found → create new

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


func root(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "welcome at url shortner")
}
func generateShortUrl(w http.ResponseWriter, r *http.Request) {
	var data struct {
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	fmt.Println("url :", data.URL)
	// short := generateUrl(data.URL)
	// fmt.Println("short url :", short)
	fmt.Printf("\n")
	short, err := createdEntryToDB(data.URL)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	fmt.Println("short url :", short)

	response := map[string]string{
		"shortUrl": short,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response) //header me set krke response send kr do

}
func main() {
	database.ConnectMongo()

	//handler functions with api routes
	http.HandleFunc("/", root)
	http.HandleFunc("/shortUrl", generateShortUrl)

	const Port = 4000
	fmt.Printf("Starting server at port %d...\n\n", Port)
	err := http.ListenAndServe(fmt.Sprintf(":%d", Port), nil)
	if err != nil {
		fmt.Println("Error on starting server:", err)
	}

}
