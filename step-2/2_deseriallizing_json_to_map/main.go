package main

import (
	"encoding/json"
	"fmt"
)

func DeserializeStringMap(data string) (map[string]string, error) {
	var seriallizedData map[string]string

	err := json.Unmarshal([]byte(data), &seriallizedData)

	if err != nil {
		return map[string]string{}, err
	}

	return seriallizedData, nil
}

func main() {
	fmt.Println(DeserializeStringMap(`{"name": "John", "age": "30", "Gender": "male"}`))
}
