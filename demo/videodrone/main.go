/*
How to run

	go run ./demo/videodrone
*/

package main

func main() {
	go startJoystick()
	startDrone()
}
