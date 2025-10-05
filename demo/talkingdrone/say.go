package main

import (
	"time"

	"github.com/hybridgroup/go-sayanything/pkg/say"
	"github.com/hybridgroup/go-sayanything/pkg/tts"
)

var (
	t tts.Speaker
	p *say.Player

	statements chan string
)

var (
	format        = "wav"
	lastCommented time.Time
	lastComment   string
)

func prepareVoice() error {
	if *lang == "" || *voice == "" {
		panic("must select a voice")
	}

	t = tts.NewPiper(*lang, *voice)
	if err := t.Connect(*voiceDir); err != nil {
		return err
	}
	if *useGPU {
		t.(*tts.Piper).UseGPU(true)
	}

	p = say.NewPlayer(format)

	statements = make(chan string, 10)

	return nil
}

func closeVoice() {
	close(statements)

	p.Close()
	t.Close()
}

func Comment(what string) {
	switch {
	case what == lastComment:
		// nothing new to say
		return
	case time.Since(lastCommented) > 10*time.Second:
		lastCommented = time.Now()
		lastComment = what
		sayAnything(what)
	}
}

func Speak(what string) {
	sayAnything(what)
}

func startSpeaking() error {
	for what := range statements {
		if err := sayAnything(what); err != nil {
			return err
		}
	}

	return nil
}

func sayAnything(what string) error {
	if len(what) == 0 {
		return nil
	}

	println(what)

	data, err := t.Speech(what)
	if err != nil {
		return err
	}

	go func() {
		p.Say(data)
	}()

	return nil
}
