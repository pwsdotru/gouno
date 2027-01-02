package gouno

import "log"

type goUnoRemote struct {
	host string
	port int
}
type goUno struct {
	remote goUnoRemote
}

func Init(host string, port int) *goUno {
	log.Printf("Init %s:%d", host, port)
	uno := &goUno{
		remote: goUnoRemote{
			host: host,
			port: port,
		},
	}
	return uno
}

func (uno *goUno) Run(command string) {
	log.Printf("Run %s", command)
}
