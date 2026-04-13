package main

import (
	"fmt"
	"strings"
)

// get Item by name (case-insensitive)
func GetItembyName(item_name string) (Item, *int, error) {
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

func DeleteItemByName(item_name string) (Item, error) {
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
