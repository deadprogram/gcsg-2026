package main

import (
	"errors"
	"strconv"
	"time"

	"tinygo.org/x/drivers/lora/lorawan"
	"tinygo.org/x/drivers/lora/lorawan/region"
)

var debug string

const (
	joinTimeoutSeconds    = 180
	reconnectDelaySeconds = 15
	uplinkDelaySeconds    = 60
)

var (
	session = &lorawan.Session{}
	otaa    = &lorawan.Otaa{}
)

func main() {
	time.Sleep(5 * time.Second)
	println("*** LoRaWAN join and uplink demo ***")

	radio, err := setupLora()
	if err != nil {
		failMessage(err)
	}

	lorawan.UseRadio(radio)
	lorawan.UseRegionSettings(region.EU868())

	// Configure AppEUI, DevEUI, APPKey, and public/private Lorawan Network
	setLorawanKeys()

	// Try to join Lorawan network
	if err := lorawanJoin(); err != nil {
		failMessage(err)
	}

	// Try to periodically send an uplink sample message
	count := 0
	for {
		count++
		payload := "Hello TinyGo #" + strconv.Itoa(count)

		lorawanUplink(payload)

		println("Sleeping for", uplinkDelaySeconds, "sec")
		time.Sleep(time.Second * uplinkDelaySeconds)
	}
}

func lorawanJoin() error {
	start := time.Now()
	for time.Since(start) < joinTimeoutSeconds*time.Second {
		println("Trying to join LoRaWAN network...")
		err := lorawan.Join(otaa, session)
		if err == nil {
			println("Connected to LoRaWAN network!")
			return nil
		}
		println("Error:", err, "retrying in", reconnectDelaySeconds, "seconds")
		time.Sleep(time.Second * reconnectDelaySeconds)
	}

	return errors.New("Unable to join LoRaWAN network")
}

func lorawanUplink(payload string) {
	if err := lorawan.SendUplink([]byte(payload), session); err != nil {
		println("Uplink error:", err)
		return
	}
	
	println("Uplink success, msg=", payload)
}

func failMessage(err error) {
	for {
		println("FATAL:", err)
		time.Sleep(time.Second)
	}
}
