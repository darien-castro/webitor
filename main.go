package main

import (
	"log"
	"path/filepath"

	"github.com/crgimenes/glaze"
)

type state struct {
	val int
}

func (s *state) SetVal(x int) int {
	s.val = x
	return s.val
}

func (s *state) Increment() int {
	s.val++
	return s.val
}

func (s *state) ReturnVal() int {
	return s.val
}

func main() {
	absPath, err := filepath.Abs("frontend/index.html")
	if err != nil {
		log.Fatal(err)
	}

	w, err := glaze.New(true)
	if err != nil {
		log.Fatal(err)
	}
	defer w.Destroy()

	w.SetTitle("Webitor")
	w.SetSize(800, 600, glaze.HintNone)

	if _, err := glaze.BindMethods(w, "state", &state{}); err != nil {
		log.Fatal(err)
	}

	w.Navigate("file://" + absPath)
	w.Run()
}
