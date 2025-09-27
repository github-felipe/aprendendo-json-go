package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type User struct {
	Fullname string
	Age      int `json:"user_age"`
}

func main() {
	strjson := `{"fullname":"Felipe", "user_age":22}`

	var val User

	err := json.Unmarshal([]byte(strjson), &val)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(val)
	fmt.Println(val.Fullname)
	fmt.Println(val.Age)
}
