package main

import "context"

func main() {
	initMCP(context.Background())
	defer closeMCP()

	checkForSomethingToSay()
}
