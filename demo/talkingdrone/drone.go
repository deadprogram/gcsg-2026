package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/dji/tello"
)

var (
	robot      *gobot.Robot
	drone      = tello.NewDriver("8890")
	flightData *tello.FlightData

	mcpConnected bool
)

func startDrone() {
	proxy, _ := net.DialUDP("udp", nil, &net.UDPAddr{IP: []byte{127, 0, 0, 1}, Port: 6789, Zone: ""})
	defer proxy.Close()

	drone.On(tello.VideoFrameEvent, func(data interface{}) {
		pkt := data.([]byte)
		proxy.Write(pkt)
	})

	drone.On(tello.FlightDataEvent, func(data interface{}) {
		// TODO: protect flight data from race condition
		flightData = data.(*tello.FlightData)
	})

	drone.On(tello.ConnectedEvent, func(data interface{}) {
		fmt.Println("Connected")
		drone.StartVideo()
		drone.SetVideoEncoderRate(tello.VideoBitRateAuto)
		drone.SetExposure(1)
		gobot.Every(time.Second, func() {
			drone.StartVideo()
		})

		gobot.Every(10*time.Second, func() {
			initMCP(context.Background())

			checkForSomethingToSay()
		})

	})

	defer closeMCP()

	robot = gobot.NewRobot("tello",
		[]gobot.Connection{joyAdaptor},
		[]gobot.Device{drone, stick},
	)

	robot.Start()
}
