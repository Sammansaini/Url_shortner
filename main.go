package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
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
	fmt.Println("hashed string or short url : ", hash)
	shortUrl := hash[:8]
	return shortUrl
}
func createdEntryToDB(original_url string) {
	var short_url = generateUrl(original_url)
	id := short_url
	data := URL{
		Id:           id,
		Original_url: original_url,
		Short_url:    short_url,
		Created_At:   time.Now(),
	}
	fmt.Println(data)

	fmt.Println("created at MongoDB")
}
func root(w http.ResponseWriter, r *http.Request) {
	fmt.Println("root function called")
}
func generateShortUrl(w http.ResponseWriter, r *http.Request) {
	// url := "https://www.linkedin.com/in/samman-saini-671b09227/"
	var data struct {
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	fmt.Println("url :", data.URL)
	short := generateUrl(data.URL)
	fmt.Println("short url :", short)
}
func main() {
	fmt.Println("starting server at.....")
	// url := "https://www.linkedin.com/in/samman-saini-671b09227/"
	// var short_url = generateUrl(url)
	// fmt.Println("short url : ", short_url)
	// createdEntryToDB(url)

	//handler functions with api routes
	http.HandleFunc("/", root)
	http.HandleFunc("/shortUrl", generateShortUrl)

	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Error on starting server:", err)
	}

}
