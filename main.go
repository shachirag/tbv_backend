package main

import "tbvAssistant/app"

// @title TBV Assistant
// @version 0.0.1
// @description TBV Assistant Backend (in GoLang)
// @contact.name Chirag Sharma
// @license.name MIT
// @host a65kvsczmw.us-east-2.awsapprunner.com
func main() {
	err := app.SetupAndRunApp()
	if err != nil {
		panic(err)
	}
}
