package main

import (
	"github.com/ijshd7/datanexus/cmd"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cmd.Execute()
}
