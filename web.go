package main

import (
	"embed"
	"io/fs"

	"github.com/simple-demo-app-for-bmad/todo/cmd"
)

//go:embed all:web/dist
var webDistEmbed embed.FS

func init() {
	sub, err := fs.Sub(webDistEmbed, "web/dist")
	if err != nil {
		panic("web/dist embed: " + err.Error())
	}
	cmd.WebFS = sub
}
