package main

import (
	"machine"
	"time"

	"tinygo.org/x/drivers/lora"
	"tinygo.org/x/drivers/sx126x"
)

const (
	rxTimeoutMs = 1000
	txTimeoutMs = 5000
)

var (
	spi                        = machine.SPI1
	nssPin, busyPin, dio1Pin   = machine.GP13, machine.GP7, machine.GP6
	rxPin, txLowPin, txHighPin = machine.GP9, machine.GP8, machine.GP8

	loraRadio *sx126x.Device
)

func main() {
	time.Sleep(3 * time.Second)

	println("\n# TinyGo Lora RX/TX test")
	println("# ----------------------")

	setupLora()

	for {
		receiveLora()
		transmitLora()
		time.Sleep(500 * time.Millisecond)
	}
}

func setupLora()  {
	// initialize SPI interface
	spi.Configure(machine.SPIConfig{
		Mode:      0,
		Frequency: 8 * 1e6,
		SDO:       machine.SPI1_SDO_PIN,
		SDI:       machine.SPI1_SDI_PIN,
		SCK:       machine.SPI1_SCK_PIN,
	})

	// Create the driver
	loraRadio = sx126x.New(spi)
	loraRadio.SetDeviceType(sx126x.DEVICE_TYPE_SX1262)

	// Create radio controller
	rc := sx126x.NewRadioControl(nssPin, busyPin, dio1Pin, rxPin, txLowPin, txHighPin)
	loraRadio.SetRadioController(rc)

	// Detect the device
	state := loraRadio.DetectDevice()
	if !state {
		panic("sx126x not detected.")
	}

	loraConf := lora.Config{
		Freq:           lora.MHz_868_1,
		Bw:             lora.Bandwidth_125_0,
		Sf:             lora.SpreadingFactor9,
		Cr:             lora.CodingRate4_7,
		HeaderType:     lora.HeaderExplicit,
		Preamble:       12,
		Iq:             lora.IQStandard,
		Crc:            lora.CRCOn,
		SyncWord:       lora.SyncPrivate,
		LoraTxPowerDBm: 20,
	}

	loraRadio.LoraConfig(loraConf)
}

func receiveLora() {
	println("receiving Lora for 10 seconds")

	start := time.Now()
	for time.Since(start) < 10*time.Second {
		data, err := loraRadio.Rx(rxTimeoutMs)
		if err != nil {
			println("RX Error: ", err)
			return
		}

		if data != nil {
			println("Packet Received: len=", len(data), string(data))
		}
	}
	println("end Lora RX")
}

var txmsg = []byte("@rp2040: hello, TinyGo!")

func transmitLora() {
	println("LORA TX size=", len(txmsg), " -> ", string(txmsg))

	err := loraRadio.Tx(txmsg, txTimeoutMs)
	if err != nil {
		println("TX Error:", err)
	}
}
