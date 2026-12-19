package main

import (
	httpserver "helpdesk/httpServer"
	"log"
)

func main() {

	if err := httpserver.StartHTTPServer(nil); err != nil {
		log.Fatal(err)
	}

}
