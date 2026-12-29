// Command
package main

import "github.com/DanielRivasMD/Hypnos/cmd"

func main() {
	cmd.InitDocs()
	cmd.BuildCommands()
	cmd.Execute()
}
