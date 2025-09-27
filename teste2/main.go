package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type User struct {
	Fullname string `json:"fullname,omitempty"`
	Age      int    `json:"user_age"`
}

func main() {
	usuario := User{
		Fullname: "Felipe",
		Age:      22,
	}

	b, err := json.Marshal(usuario)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(b))
}
