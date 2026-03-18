// Simple Go RESTful API for Todos
package main

import (
    "encoding/json"
    "log"
    "net/http"
)

var todos = []map[string]string{{"text": "Buy Milk"}}

func getTodos(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(todos)
}

func createTodo(w http.ResponseWriter, r *http.Request) {
    var newTodo map[string]string
    _ = json.NewDecoder(r.Body).Decode(&newTodo)
    todos = append(todos, newTodo)
    json.NewEncoder(w).Encode(newTodo)
}

func main() {
    http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case "GET":
            getTodos(w, r)
        case "POST":
            createTodo(w, r)
        default:
            http.Error(w, "Unsupported method", http.StatusBadRequest)
        }
    })
    log.Fatal(http.ListenAndServe(":8080", nil))
}