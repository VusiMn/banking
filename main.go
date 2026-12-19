package main

import (
	"log"

	"github.com/vusimn/banking/app"
	"github.com/vusimn/banking-lib/logger"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {

	log.Println("started  now now")
	logger.Info("Start our application")
	app.Start()
}
