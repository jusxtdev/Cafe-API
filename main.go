package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

/*
Cafe API ☕
GET
- menu
POST
- add item
PUT
- update item
DELETE
- remove item
*/

type Item struct {
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	IsAvailable bool    `json:"is_available"`
}

var Items []Item

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    []Item `json:"data,omitempty"` // omitempty - if the field is null this will skip the field when converting to json
}

func main() {
	fmt.Println("Server Started ...")
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", home)
	mux.HandleFunc("GET /items", getMenu)
	mux.HandleFunc("GET /items/{name}", getItem)
	mux.HandleFunc("POST /items", addItem)
	mux.HandleFunc("PUT /items", updateItem)
	mux.HandleFunc("DELETE /items/{name}", deleteItem)

	http.ListenAndServe(":8000", mux)
}

// GET Routes
func home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	msg := "Cafe API ☕"
	w.Write([]byte(msg))
}

func getMenu(w http.ResponseWriter, r *http.Request) {
	var data []Item = Items

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "All items on the menu",
		Data:    data,
	})
}

func getItem(w http.ResponseWriter, r *http.Request) {
	item_name := r.PathValue("name")
	requestedItem, _, err := getItembyName(item_name)
	if err != nil {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(Response{
			Status:  "failure",
			Message: err.Error(),
		})
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "Fetched item successfully",
		Data:    []Item{requestedItem},
	})

}

// POST Routes
func addItem(w http.ResponseWriter, r *http.Request) {
	// 1 - get and convert the json string from r.Body to Go struct
	// Go struct variable to store incoming JSON
	var data Item

	// Decode the JSON string into an Item struct and store it in data
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		// json string is invalid
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(Response{
			Status:  "failure",
			Message: "Invalid JSON",
		})
		return
	}

	// 2 - Add item object to Items slice
	Items = append(Items, data)

	// 3 - Respond with 201
	// Below code could also be wrapped inside a helper to prevent repetition
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "New item added successfully",
	})
}

// PUT Routes
func updateItem(w http.ResponseWriter, r *http.Request) {
	// body struct
	type UpdateBody struct {
		Name        *string  `json:"name"`
		Price       *float64 `json:"price"`
		IsAvailable *bool    `json:"is_available"`
	}

	// decode the body
	var reqBody UpdateBody
	err := json.NewDecoder(r.Body).Decode(&reqBody)

	// error handling
	if err != nil || reqBody.Name == nil{
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(Response{
			Status:  "failure",
			Message: "Invalid JSON",
		})
		return
	}

	// get the requested item's index
	_, reqItemIndex, err := getItembyName(*reqBody.Name)
	if err != nil {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(Response{
			Status:  "failure",
			Message: err.Error(),
		})
		return
	}

	// check which values were provided and update the fields
	itemToUpdate := &Items[*reqItemIndex]
	if reqBody.Price != nil {
		itemToUpdate.Price = *reqBody.Price
	} else if reqBody.IsAvailable != nil {
		itemToUpdate.IsAvailable = *reqBody.IsAvailable
	}

	// return updated item
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "Updated Item successfully",
		Data: append([]Item{}, Items[*reqItemIndex]),
	})
}

// DELETE Route
func deleteItem(w http.ResponseWriter, r *http.Request) {
	item_name := r.PathValue("name")
	poppedItem, err := deleteItemByName(item_name)
	if err != nil {
		w.Header().Set("Content-type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(Response{
			Status:  "failure",
			Message: "Item not found",
		})
		return
	}
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "Deleted item successfully",
		Data:    []Item{poppedItem},
	})
}

// ====    HELPERS    ====
// get Item by name (case-insensitive)
func getItembyName(item_name string) (Item, *int, error) {
	item_name = strings.ToLower(item_name)

	// loop over items ([]Item)
	for index, item := range Items {
		existingItemName := strings.ToLower(item.Name)
		// if requested item name matches current item name
		// return the Item matched
		if existingItemName == item_name {
			return Items[index], &index, nil
		}
	}
	return Item{}, nil, fmt.Errorf("Item %s not found", item_name)
}

func deleteItemByName(item_name string) (Item, error) {
	// find item index
	item_name = strings.ToLower(item_name)

	// loop over items ([]Item)
	for index, item := range Items {
		existingItemName := strings.ToLower(item.Name)
		var requestedItem Item
		// if requested item is found then pop and return it
		if existingItemName == item_name {
			requestedItem = Items[index]
			Items = append(Items[:index], Items[index+1:]...)
			return requestedItem, nil
		}
	}
	return Item{}, fmt.Errorf("Item %s not found", item_name)
	// pop the item
}
