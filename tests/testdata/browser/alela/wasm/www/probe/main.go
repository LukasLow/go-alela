package main

import "syscall/js"

func main() {
	root := js.Global().Get("document").Get("body").Get("dataset")
	root.Set("boots", root.Get("boots").String()+"!")
}
