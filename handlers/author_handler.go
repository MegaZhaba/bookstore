package handlers

import (
	"encoding/json"
	"net/http"

	"bookstore/models"
)

var authors = make(map[int]models.Author)
var authorID = 1

// GET /authors
func GetAuthors(w http.ResponseWriter, r *http.Request) {
	var list []models.Author
	for _, a := range authors {
		list = append(list, a)
	}
	json.NewEncoder(w).Encode(list)
}

// POST /authors
func CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var author models.Author
	json.NewDecoder(r.Body).Decode(&author)

	if author.Name == "" {
		http.Error(w, "Name required", http.StatusBadRequest)
		return
	}

	author.ID = authorID
	authorID++
	authors[author.ID] = author

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(author)
}
