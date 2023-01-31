package main

import (
	"machine"

	"errors"

	"tinygo.org/x/drivers/lora"
	"tinygo.org/x/drivers/sx126x"
)

// do sx126x setup here
func setupLora() (lora.Radio, error) {
	radio := sx126x.New(machine.SPI3)
	radio.SetDeviceType(sx126x.DEVICE_TYPE_SX1262)

	// Create radio controller for target
	radio.SetRadioController(sx126x.NewRadioControl())

	if state := radio.DetectDevice(); !state {
		return nil, errors.New("LoRa radio not found")
	}

	return radio, nil
}
