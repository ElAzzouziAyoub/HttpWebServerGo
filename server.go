package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Student struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Age     int      `json:"age"`
	Address string   `json:"address"`
	Courses []string `json:"courses"`
}

var students = []Student{
	{
		ID:      1,
		Name:    "Jane Doe",
		Age:     20,
		Address: "101 Maple St",
		Courses: []string{"Go", "Algorithm"},
	},
}

func handleGetStudent(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
}

func handlePostStudent(w http.ResponseWriter, r *http.Request) {
	var student Student

    // Decode incoming JSON
    if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    // Assign ID safely
    student.ID = len(students) + 1
    students = append(students, student)

    // Send response
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(student)
	
}

func handler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		handleGetStudent(w, r)
	case http.MethodPost:
		handlePostStudent(w, r)
	default:
		w.WriteHeader(http.StatusNotImplemented)
	}

}

func main() {
	http.HandleFunc("/students", handler)
	log.Println("Server running on port :8080")
	http.ListenAndServe(":8080", nil)
}
