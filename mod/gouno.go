package gouno

import "log"

type goUno struct {
}

func NewGoUno() *goUno {
	uno := &goUno{}
	return uno
}

func (conf *goUno) Init() bool {
	log.Printf("Init")
	return true
}
