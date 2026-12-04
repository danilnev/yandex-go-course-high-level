package main

import (
	"fmt"
)

func BuildHTTPRequest(method, url, host, headers, body string) string {
	resultString := fmt.Sprintf("%s %s HTTP/1.1\n", method, url)

	resultString = fmt.Sprintf("%sHost: %s\n%s\n%s", resultString, host, headers, body)

	return resultString
}

func main() {
	fmt.Println(BuildHTTPRequest(
		"POST",
		"/api/users",
		"example.com",
		"Content-Type: application/json\r\nAuthorization: Bearer abc123\r\n",
		`{"name":"John Doe","email":"johndoe@example.com","password":"123456"}`,
	))
}
