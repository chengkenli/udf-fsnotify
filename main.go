package main

import (
	"udf-fsnotify/run"
	"udf-fsnotify/util"
)

func main() {
	util.Init()
	run.Run()
}
