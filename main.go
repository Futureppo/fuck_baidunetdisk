package main

import (
	"os"

	"fuck_baidunetdisk/internal/app"
)

var version = "dev"

func main() {
	app.Version = version
	os.Exit(app.RunMain())
}
