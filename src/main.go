package main

import (
	"ObjectStorage/controller"
	"ObjectStorage/model/storage"
	"ObjectStorage/utils/configuration"
)

func main() {
	configuration.InitGlobalConfig()
	storage := storage.NewStorage()
	controller.ServerLoop(storage)
}