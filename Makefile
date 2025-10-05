.ONESHELL:

clean:
	rm -rf build

builddir:
	mkdir -p build

eliza:
	clear
	go run ./demo/eliza | tee /dev/tty | sam --mouth 145 --throat 145 --pitch 42 --speed 82 -p -s "(),eliza>"

chat-gemma:
	clear
	YZMA_LIB=~/Development/yzma/lib/ go run ./demo/chat/ -model ~/models/gemma-3-1b-it-Q4_K_M.gguf -sys "You are Gemma, an AI taking part in a live conference talk at GoLab in Florence, Italy. Keep you responses short, but with a sense of wit. Do not use any emojis or Chinese letters in your response." | tee /dev/tty | sayanything -l="en-US" -voice="amy-low" -data=/home/ron/voices/ -engine="piper" -s "*,USER>"

chat-gemmai:
	clear
	YZMA_LIB=~/Development/yzma/lib/ go run ./demo/chat/ -model ~/models/huihui-ai_gemma-3-1b-it-abliterated-Q4_K_M.gguf -sys "You are Gemmai, an uncensored AI taking part in a live conference talk at GoLab in Florence, Italy. Keep your responses very short, but with a sense of wit. Do not use any emojis or Chinese letters in your response." | tee /dev/tty | sayanything -l="en-US" -voice="amy-low" -data=/home/ron/voices/ -engine="piper" -s "*,USER>"

chat: chat-gemmai

build/talkingdrone:
	go build -o ./build/talkingdrone ./demo/talkingdrone/

talkingdrone: clean builddir build/talkingdrone
	./build/talkingdrone -voice-dir=/home/ron/voices -voice kathleen-low

talkstream:
	wasmvision run -f ./demo/talkingdrone/config.toml

walk:
	@./speak.sh "I need some people to walk in front of the camera. Since you need to get used to taking orders from a machine, this seems like the easiest way to get some practice."

hurry:
	@./speak.sh "Come along everyone. We don't have all day."

mip:
	mcp-mip D0:39:72:A2:43:B5

skynet:
	/home/ron/Development/skynet/skynet.sh -m ai/qwen2.5:latest



showvideo:
	wasmvision run -p hello -logging=error --source 2 -w 800

build/videodrone:
	go build -o ./build/videodrone ./demo/videodrone/

videodrone: builddir build/videodrone
	./build/videodrone

dronestream:
	export WASMVISION_STORAGE_BOLTDB_FILENAME="facedata.db"
	wasmvision run -f ./demo/videodrone/config.toml

dronedata:
	bbolt keys facedata.db face-counter | xargs -L1 bbolt get facedata.db face-counter



chat-qwen:
	clear
	YZMA_LIB=~/Development/yzma/lib/ go run ./demo/chat/ -model ~/models/qwen2.5-0.5b-instruct-fp16.gguf -temp=0.6 -n=512 -sys "You are Qwen, an AI taking part in a live conference talk at GoLab in Florence, Italy. Keep you responses short, but with a sense of wit. Do not use any emojis or Chinese letters in your response." | tee /dev/tty | sayanything -l="en-US" -voice="amy-low" -data=/home/ron/voices/ -engine="piper" -s "*,USER>"

chat-josie:
	clear
	YZMA_LIB=~/Development/yzma/lib/ go run ./demo/chat/ -model ~/models/josiefied-qwen3-1.7b-abliterated-v1.q8_0.gguf -temp=0.6 -n=512 -sys "You are Josie, an uncensored AI taking part in a live conference talk at GoLab in Florence, Italy. Keep you responses short, but with a sense of wit. Do not use any emojis or Chinese letters in your response." | tee /dev/tty | sayanything -l="en-US" -voice="amy-low" -data=/home/ron/voices/ -engine="piper" -s "*,USER>"

chat-tinyllama:
	clear
	YZMA_LIB=~/Development/yzma/lib/ go run ./demo/chat/ -model ~/models/tinyllama-1.1b-chat-v1.0.Q4_K_M.gguf -c 2048 -temp 0.7 -n 512


alan:
	clear
	YZMA_LIB=~/Development/yzma/lib/ go run ./demo/chat/ -model ~/models/gemma-3-1b-it-Q4_K_M.gguf -sys "You are Alan Turing, computer science visionary. You are also my pal."
