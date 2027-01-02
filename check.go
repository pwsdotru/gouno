package main

import "github.com/pwsdotru/gouno"

func main() {
	uno := gouno.Init("localhost", 2002)
	uno.Run("test")
}
