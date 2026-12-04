package main

import (
	_ "embed"
	"fmt"

	"github.com/fatih/color"
	"github.com/urfave/cli/v3"
)

//go:embed .version
var version string

//go:embed .hash
var hash string

//go:embed .date
var date string

//go:embed .go_version
var go_version string

func PrintVersion(cmd *cli.Command) {
	boldRed := color.New(color.FgRed, color.Bold)
	boldRed.Println(`  ______  _____      ______                     ______             
 / _____)/ ___ \    (_____ \           _       / _____)            
| /  ___| |   | |___ _____) )___  ____| |_ ___| /  ___  ____ ____  
| | (___) |   | (___)  ____/ _  |/ ___)  _|___) | (___)/ _  )  _ \ 
| \____/| |___| |   | |   ( ( | | |   | |__   | \____/( (/ /| | | |
 \_____/ \_____/    |_|    \_||_|_|    \___)   \_____/ \____)_| |_|`)
	fmt.Println()
	boldRed.Print("Version:      ")
	fmt.Println(version)
	boldRed.Print("Commit:       ")
	fmt.Println(hash)
	boldRed.Print("Date:         ")
	fmt.Println(date)
	boldRed.Print("GO Version:   ")
	fmt.Println(go_version)
}
