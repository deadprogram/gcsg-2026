/*
How to run

	go run ./demo/autodrone
*/

package main

func main() {
	go startJoystick()
	startDrone()
}
