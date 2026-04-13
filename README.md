## Cafe API
A RESTful API for managing a cafe menu system that allows clients to retrieve, add, update, and delete menu items with properties like price and availability status. It uses Go's built-in http package to handle CRUD operations with JSON request/response formatting

## Stack
- Language - Golang
- HTTP Framework - `net/http`

## Routes
### GET Routes
#### 1. `GET /`
- Root path responding with text - 'Cafe API ☕'

#### 2. `GET /items`
- Returns an array containg items on the menu

### 3. `GET /items/{name}`
- Return an array containing a single requested item
- uses `getItembyName` helper function to fetch the requested item by it's name
- if two entities have the same name, the first match will be returned by the helper function

### POST Route
#### `POST /items`
- Expected request body ->
```json
{
    "name" // string
    "price" // float64
    "is_available" // boolean (has no default value)
}
```
- Responds with status code `422` in case of invalid request body
- Adds a new item to an array of `Item`
- Responds with status code `201` on successful creation

### PUT Route
#### `PUT /items`
- Expected request body ->
```json
{
    "name" // string (required)
    "price" // float64 (optional)
    "is_available" // boolean (optional)
}
```
- Responds with status code `422` in case of invalid request body or missing required `name` field
- Updates an existing item's price and/or availability status based on the provided fields
- Only the fields specified in the request body will be updated; omitted fields remain unchanged
- Responds with status code `200` on successful update along with the updated item data

### DELETE Route
#### `DELETE /items/{name}`
- Path parameter `name` specifies the item to be deleted
- Uses `deleteItemByName` helper function to locate and remove the requested item by its name
- if two entities have the same name, the first match will be deleted
- Responds with status code `404` in case the requested item is not found
- Removes the item from the array of `Item`
- Responds with status code `200` on successful deletion along with the deleted item data
