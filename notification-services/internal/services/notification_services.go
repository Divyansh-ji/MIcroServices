package services

import "log"

func EmailServices(name string, email string) {
	log.Println("Sending the Welcome Email to %s <%s>\n", name, email)
}
