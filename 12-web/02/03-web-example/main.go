/*

*- 3 endpoint’li,
*- get işlemleri tarayıcıdan,
*- post işlemleri postmanden test edilebilen bir web uygulaması.

?methods-get(/hello) , get(/items) , post(/items) with endpoints
*/

package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

type Item struct {
	Name string `json:"name"`
}

var (
	items []Item
	mu    sync.Mutex
)

func helloHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Write([]byte("hello, world!"))
}

func getItemsHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "nly get allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("cnt-type", "application/json")
	mu.Lock()
	json.NewEncoder(w).Encode(items)
	mu.Unlock()
}

func postItemsHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Only post allowed", http.StatusMethodNotAllowed)
		return
	}

	var newItem Item
	if err := json.NewDecoder(r.Body).Decode(&newItem); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	mu.Lock()
	items = append(items, newItem)
	mu.Unlock()

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("item added"))
}

func main() {

	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getItemsHandler(w, r)
		} else if r.Method == http.MethodPost {
			postItemsHandler(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.ListenAndServe(":8080", nil)
}
