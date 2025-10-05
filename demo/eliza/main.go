package main

import (
	_ "embed"
	"time"

	"github.com/deosjr/whistle/lisp"
)

//go:embed eliza.lisp
var eliza string

func main() {
	time.Sleep(time.Second)

	l := lisp.New()
	sexprs, err := lisp.Multiparse(eliza)
	if err != nil {
		fail(err)
	}

	for _, def := range sexprs {
		_, err := l.EvalExpr(def)
		if err != nil {
			fail(err)
		}
	}

	done()
}

func done() {
	for {
		time.Sleep(time.Minute)
	}
}

func fail(err error) {
	for {
		println(err.Error())
		time.Sleep(time.Second)
	}
}
