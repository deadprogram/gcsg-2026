camera:
	cd ./demo/showvideo; go run . 2; cd ../..

blinky:
	cd ./demo/blinky; tinygo flash -size short -target=pico .; cd ../..

sx126x:
	cd ./demo/sx126x; tinygo flash -size short -target=pico -monitor .; cd ../..

yobadge:
	cd ./demo/yobadge; tinygo flash -size short -target=pybadge .; cd ../..

lorawan:
	cd ./demo/lorawan; tinygo flash -size short -target=lorae5 -monitor .; cd ../..

flightbadge:
	cd ./demo/flightbadge; tinygo flash -size short -target=pybadge .; cd ../..
