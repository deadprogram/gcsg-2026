/*
How to run

	go run ./demo/talkingdrone
*/

package main

func main() {
	handleFlags()

	prepareVoice()
	defer closeVoice()

	go startSpeaking()

	go startJoystick()
	startDrone()
}
