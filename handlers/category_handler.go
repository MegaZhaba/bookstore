package handlers

import (
	"encoding/json"
	"net/http"

	"bookstore/models"
)

var categories = make(map[int]models.Category)
var categoryID = 1

// GET /categories
func GetCategories(w http.ResponseWriter, r *http.Request) {
	var list []models.Category
	for _, c := range categories {
		list = append(list, c)
	}
	json.NewEncoder(w).Encode(list)
}

// POST /categories
func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	json.NewDecoder(r.Body).Decode(&category)

	if category.Name == "" {
		http.Error(w, "Name required", http.StatusBadRequest)
		return
	}

	category.ID = categoryID
	categoryID++
	categories[category.ID] = category

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(category)
}
