package main

func main() {
	cfg := &config{
		commands: getCommands(),
		Next: "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
		Previous: "",
	}
	startRepl(cfg)
}