```mermaid
flowchart LR
subgraph talkingdrone
    subgraph joystick
        dualshock4
    end
    subgraph drone
        dualshock4-->flightcontrol
        videostream
		speaking
    end
end
subgraph Speaking
    speaking-->sayanything
    sayanything-->Piper

end
Piper-->GPU
subgraph wasmVision engine
    videostream<--UDP-->Capture
    Runtime[WASM Runtime]
    Runtime<-->Datastore
	Runtime<-->MCP[MCP Server]
	speaking<--http-->MCP
    Capture--frame-->Runtime
    Capture<-->OpenCV
    Runtime<-->llama.cpp
    llama.cpp<-->Model[Vision Language Model]
end
llama.cpp<--CUDA-->GPU
subgraph wasmVision processors
    Runtime--frame-->vlm.wasm
	vlm.wasm--caption-->Datastore
end
subgraph DJI Tello
    flightcontrol<-- WiFi -->droneflight
    videostream<-- WiFi -->dronevideo
end
```

```mermaid
flowchart LR
subgraph talkingdrone
    subgraph joystick
        dualshock4
    end
    subgraph drone
        dualshock4-->flightcontrol
        videostream
		speaking
    end
end
subgraph DJI Tello
    flightcontrol<-- WiFi -->droneflight
    videostream<-- WiFi -->dronevideo
end
```

```mermaid
flowchart LR
subgraph talkingdrone
    subgraph joystick
        dualshock4
    end
    subgraph drone
        dualshock4-->flightcontrol
        videostream
        speaking
    end
end
subgraph wasmVision engine
    videostream<--UDP-->Capture
    Runtime[WASM Runtime]
    Runtime<-->Datastore
    Capture--frame-->Runtime
    Capture<-->OpenCV
    Runtime<-->llama.cpp
    llama.cpp<-->Model[Vision Language Model]
end
llama.cpp<--CUDA-->GPU
subgraph wasmVision processors
    Runtime--frame-->vlm.wasm
	vlm.wasm--caption-->Datastore
end
```

```mermaid
flowchart LR
subgraph talkingdrone
    subgraph joystick
        dualshock4
    end
    subgraph drone
        dualshock4-->flightcontrol
        videostream
		speaking
    end
end

subgraph wasmVision engine
    Runtime[WASM Runtime]
	speaking<--http-->MCP
    Runtime<-->Datastore
	Runtime<-->MCP[MCP Server]
end
subgraph wasmVision processors
    Runtime--frame-->vlm.wasm
	vlm.wasm--caption-->Datastore
end
```

```mermaid
flowchart LR
subgraph talkingdrone
    subgraph joystick
        dualshock4
    end
    subgraph drone
        dualshock4-->flightcontrol
        videostream
		speaking
    end
end
Piper-->GPU
subgraph wasmVision engine
    Runtime[WASM Runtime]
    Runtime<-->Datastore
	Runtime<-->MCP[MCP Server]
	speaking<--http-->MCP
end
subgraph wasmVision processors
    Runtime--frame-->vlm.wasm
	vlm.wasm--caption-->Datastore
end
subgraph Speaking
    speaking-->sayanything
    sayanything-->Piper

end
```