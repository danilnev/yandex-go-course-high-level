package main

import (
	"fmt"
)

func BuildHTTPResponse(statusLine, headers, body string) string {
	resultString := fmt.Sprintf("%s\r\n%s\r\n%s", statusLine, headers, body)

	return resultString
}

func main() {
	fmt.Println(BuildHTTPResponse(
		"HTTP/1.1 404 Not Found",
		"Content-Type: text/html\r\nDate: Tue, 3 Jun 2025 19:00:00 GMT\r\n",
		"<h1>Not Found</h1>",
	))
}
