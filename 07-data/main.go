// Section 7: Working with Data — Files, JSON, HTTP clients
// Java analogy:
//   encoding/json = Jackson ObjectMapper
//   json.Marshal  = objectMapper.writeValueAsString()
//   json.Unmarshal = objectMapper.readValue()
//   `json:"name"` struct tag = @JsonProperty("name")
//   net/http.Get  = HttpClient.get() / RestTemplate.getForObject()
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	// Marshal: Go struct → JSON string (like Jackson writeValueAsString)
	u := User{ID: 1, Name: "Gladys", Email: "gladys@example.com"}
	data, err := json.Marshal(u)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("JSON:", string(data))

	// Write to file
	if err := os.WriteFile("user.json", data, 0644); err != nil {
		log.Fatal(err)
	}

	// Read back and Unmarshal: JSON → Go struct
	raw, err := os.ReadFile("user.json")
	if err != nil {
		log.Fatal(err)
	}
	var decoded User
	if err := json.Unmarshal(raw, &decoded); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Decoded: %+v\n", decoded)
}
