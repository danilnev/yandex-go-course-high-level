package main

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseHTTPStatus(statusLine string) (code int, reason string) {
	splittedStatusLine := strings.Split(statusLine, " ")

	statusCode, _ := strconv.Atoi(splittedStatusLine[1])

	reasonPhrase := strings.Join(splittedStatusLine[2:], " ")

	return statusCode, reasonPhrase

}

func main() {
	fmt.Println(ParseHTTPStatus("HTTP/1.1 418 I'm a teapot"))
}
