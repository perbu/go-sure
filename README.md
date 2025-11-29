# go-sure

Go client library and CLI for the Sure Petcare API (SureFlap, SureFeed, etc.).

## Installation

```bash
go install github.com/perbu/go-sure/cmd/go-sure@latest
```

## CLI Usage

Set credentials via environment variables or `.env` file:

```bash
export SUREHUB_EMAIL="your-email@example.com"
export SUREHUB_PASSWORD="your-password"
```

Show status:
```bash
go-sure
```

Set pet location:
```bash
go-sure outside bella
go-sure inside luna
```

## Library Usage

```go
import "github.com/perbu/go-sure"

client := gosure.NewClient(email, password)

// Get dashboard (devices, pets, households)
dashboard, err := client.GetDashboard()

// Get pets
pets, err := client.GetPets()

// Set pet position
client.SetPetPosition(petID, gosure.PetPositionOutside)
```

## Credits

Based on [sureflap-api](https://github.com/fabieu/sureflap-api) by Fabian Eulitz.

## License

BSD 3-Clause. See [LICENSE](LICENSE).
