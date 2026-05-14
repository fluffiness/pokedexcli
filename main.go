package main

func init() {
	getCommands()
}

func main() {
	cfg := NewConfig()
	repl(cfg)
}
