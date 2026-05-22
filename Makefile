.ONESHELL:

clean:
	rm -rf build

builddir:
	mkdir -p build

showvideo:
	wasmvision run -p hello -logging=error --source 2 -w 800

hello:
	whistle ./demo/eliza/hello.lisp

eliza:
	clear
	go run ./demo/eliza | tee /dev/tty | sayanything --engine sam --mouth 145 --throat 145 --pitch 42 --speed 82 -s "(),eliza>"

hellocode:
	go build -o ./build/hello ./demo/hello/

dronecode:
	go build -o ./build/talkingdrone ./demo/talkingdrone/

talkingdrone:
	./build/talkingdrone -voice-dir=/home/ron/voices -voice kathleen-low

talkstream:
	wasmvision run -f ./demo/talkingdrone/config.toml

