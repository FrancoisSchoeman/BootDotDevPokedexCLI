# Pokedex CLI

An interactive command-line Pokedex built in Go. Explore Pokémon locations, encounter wild Pokémon, attempt to catch them, and build your personal Pokedex — all from your terminal.

Uses the free [PokéAPI](https://pokeapi.co/) with a local cache to minimize network requests.

## Getting Started

**Build:**
```bash
go build
```

**Run:**
```bash
./BootDotDevPokedexCLI
```

You'll be greeted with a prompt:
```
Pokedex >
```

## Commands

| Command | Usage | Description |
|---|---|---|
| `help` | `help` | List all available commands |
| `map` | `map` | Show the next 20 location areas |
| `mapb` | `mapb` | Show the previous 20 location areas |
| `explore` | `explore <location>` | List Pokémon found in a location |
| `catch` | `catch <pokemon>` | Attempt to catch a Pokémon |
| `inspect` | `inspect <pokemon>` | View stats for a caught Pokémon |
| `pokedex` | `pokedex` | List all Pokémon you've caught |
| `exit` | `exit` | Exit the application |

## Example Session

```
Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...

Pokedex > explore pastoria-city-area
Found Pokemon:
 - tentacool
 - tentacruel
 - gyarados
 ...

Pokedex > catch gyarados
Throwing a Pokeball at gyarados...
gyarados was caught!

Pokedex > inspect gyarados
Name: gyarados
Height: 64
Weight: 2350
Stats:
  - hp: 95
  - attack: 125
  - defense: 79
  ...
Types:
  - water
  - flying

Pokedex > pokedex
Your Pokedex:
 - gyarados
```

## Catch Mechanics

Each catch attempt is randomized. A number between `0` and `base_experience + 50` is generated — success occurs if that number is below `50`. Pokémon with lower base experience are easier to catch.

## Caching

API responses are cached in memory for 5 minutes, keyed by URL. A background goroutine automatically evicts expired entries. This reduces redundant API calls when revisiting locations or re-inspecting Pokémon data.

## Project Structure

```
.
├── main.go                  # Entry point, REPL setup
├── repl.go                  # Input loop and command dispatch
├── command_*.go             # Individual command implementations
└── internal/
    ├── pokeapi/             # PokéAPI client, types, and request logic
    └── pokecache/           # Thread-safe in-memory cache with TTL
```
