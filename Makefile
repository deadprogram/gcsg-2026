.ONESHELL:

clean:
	rm -rf build

builddir:
	mkdir -p build

showvideo:
	wasmvision run -p hello -logging=error --source 2 -w 800


eliza:
	clear
	go run ./demo/eliza | tee /dev/tty | sam --mouth 145 --throat 145 --pitch 42 --speed 82 -p -s "(),eliza>"


hellocode:
	go build -o ./build/hello ./demo/hello/


dronecode:
	go build -o ./build/talkingdrone ./demo/talkingdrone/

talkingdrone:
	./build/talkingdrone -voice-dir=/home/ron/voices -voice kathleen-low

talkstream:
	wasmvision run -f ./demo/talkingdrone/config.toml



chat-gemma:
	clear
	YZMA_LIB=~/Development/yzma/lib/ go run ./demo/chat/ -model ~/models/gemma-3-1b-it-Q4_K_M.gguf -sys "You are Gemma, an AI taking part in a live conference talk at GoLab in Florence, Italy. Keep you responses short, but with a sense of wit. Do not use any emojis or Chinese letters in your response." | tee /dev/tty | sayanything -l="en-US" -voice="amy-low" -data=/home/ron/voices/ -engine="piper" -s "*,USER>"

chat-gemmai:
	clear
	YZMA_LIB=~/Development/yzma/lib/ go run ./demo/chat/ -model ~/models/huihui-ai_gemma-3-1b-it-abliterated-Q4_K_M.gguf -sys "You are Gemmai, an uncensored AI taking part in a live conference talk at GoLab in Florence, Italy. Keep your responses very short, but with a sense of wit. Do not use any emojis or Chinese letters in your response." | tee /dev/tty | sayanything -l="en-US" -voice="amy-low" -data=/home/ron/voices/ -engine="piper" -s "*,USER>"


walk:
	@./speak.sh "I need some people to walk in front of the camera. Since you need to get used to taking orders from a machine, this seems like the easiest way to get some practice."

hurry:
	@./speak.sh "Come along everyone. We don't have all day."


mip:
	mcp-mip D0:39:72:A2:43:B5

skynet:
	/home/ron/Development/skynet/skynet.sh -m ai/qwen2.5:latest

