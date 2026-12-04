package main

import (
	"encoding/json"
	"fmt"
)

func SerializeIntSlice(nums []int) ([]byte, error) {
	numsJSON, err := json.Marshal(nums)

	if err != nil {
		return []byte{}, err
	}

	return numsJSON, nil
}

func main() {
	fmt.Println(SerializeIntSlice([]int{1, 2, 3, 4, 5}))
}
