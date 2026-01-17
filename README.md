# Pokedex CLI

This is my first project in Go and my first 100% English project. Thanks to Boot.dev for creating the course!

## Description

A command-line interface (CLI) application for exploring the Pokemon world using the PokeAPI. You can explore location areas, catch Pokemon, inspect your caught Pokemon, and manage your Pokedex.

## Prerequisites

- Go version 1.24.2 or later

## Installation

1. Clone the repository:
   ```sh
   git clone https://github.com/Felipe-Druk/pokedexcli.git
   cd pokedexcli
   ```

2. Build the application:
   ```sh
   go build
   ```

## Usage

To run the application:
```sh
go run . | tee repl.log
```

This starts the interactive REPL where you can enter commands.

## Commands

The following commands are available in the Pokedex CLI:

- `help`: Displays a help message with all available commands.
- `exit`: Exit the Pokedex application.
- `map`: Displays the next 20 location areas from PokeAPI.
- `mapb`: Displays the previous 20 location areas from PokeAPI (if available in cache).
- `explore <location-area>`: Explore a specific location area to see which Pokemon are there.
- `catch <pokemon-name>`: Attempt to catch a Pokemon.
- `inspect <pokemon-name>`: Inspect a caught Pokemon's details.
- `pokedex`: List all Pokemon registered in your Pokedex.
- `clear`: Clear the console screen.

## Testing

Run the tests with:
```sh
go test ./...
```

## Ideas for Extending the Project (for Boot.dev)

You don't have to extend this project, but if you're planning to make this something you add to your personal portfolio, you should consider making it your own by adding to it. Here are just a few ideas.

- Update the CLI to support the "up" arrow to cycle through previous commands
- Simulate battles between Pokemon
- Add more unit tests
- Refactor your code to organize it better and make it more testable
- Keep Pokemon in a "party" and allow them to level up
- Allow for Pokemon that are caught to evolve after a set amount of time
- Persist a user's Pokedex to disk so they can save progress between sessions
- Use the PokeAPI to make exploration more interesting. For example, rather than typing the names of areas, maybe you are given choices of areas and just type "left" or "right"
- Random encounters with wild Pokemon
- Adding support for different types of balls (Pokeballs, Great Balls, Ultra Balls, etc), which have different chances of catching Pokemon
