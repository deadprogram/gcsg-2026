package main

import (
	_ "embed"
	"time"

	"github.com/deosjr/whistle/lisp"
)

//go:embed eliza.lisp
var eliza string

func main() {
	l := lisp.New()
	sexprs, err := lisp.Multiparse(eliza)
	if err != nil {
		fail(err)
	}

	for _, def := range sexprs[:len(sexprs)-1] {
		_, err := l.EvalExpr(def)
		if err != nil {
			println(err.Error())
		}
	}

	entrypoint := sexprs[len(sexprs)-1]
	for {
		_, err := l.EvalExpr(entrypoint)
		if err != nil {
			println(err.Error())
		}
	}
}

func fail(err error) {
	for {
		println(err.Error())
		time.Sleep(time.Second)
	}
}
