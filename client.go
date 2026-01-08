package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

type Student struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
    Age  int    `json:"age"`
}

func main() {
    newStudent := Student{Name: "Random guy", Age: 25}
    data, _ := json.Marshal(newStudent)

    resp, err := http.Post("http://localhost:8080/students", "application/json", bytes.NewBuffer(data))
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()

    var created Student
    json.NewDecoder(resp.Body).Decode(&created)
    fmt.Println("Created student:", created)



    resp, err = http.Get("http://localhost:8080/students")
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()

    var students []Student
    json.NewDecoder(resp.Body).Decode(&students)
    fmt.Println("All students:", students)
}
