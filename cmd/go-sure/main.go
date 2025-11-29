package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	gosure "github.com/perbu/go-sure"
)

func main() {
	// Load .env file if it exists (ignore error if not found)
	_ = godotenv.Load()

	email := os.Getenv("SUREHUB_EMAIL")
	password := os.Getenv("SUREHUB_PASSWORD")

	if email == "" || password == "" {
		fmt.Fprintln(os.Stderr, "Error: SUREHUB_EMAIL and SUREHUB_PASSWORD environment variables must be set")
		os.Exit(1)
	}

	client := gosure.NewClient(email, password)

	// Check for subcommands
	if len(os.Args) >= 3 {
		cmd := strings.ToLower(os.Args[1])
		petName := strings.ToLower(os.Args[2])

		var position gosure.PetPositionWhere
		switch cmd {
		case "inside", "in":
			position = gosure.PetPositionInside
		case "outside", "out":
			position = gosure.PetPositionOutside
		default:
			fmt.Fprintf(os.Stderr, "Unknown command: %s\n", cmd)
			fmt.Fprintln(os.Stderr, "Usage: go-sure [inside|outside <pet-name>]")
			os.Exit(1)
		}

		setPetPosition(client, petName, position)
		return
	}

	if len(os.Args) == 2 {
		fmt.Fprintln(os.Stderr, "Usage: go-sure [inside|outside <pet-name>]")
		os.Exit(1)
	}

	dashboard, err := client.GetDashboard()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching dashboard: %v\n", err)
		os.Exit(1)
	}

	printStatus(dashboard)
}

func setPetPosition(client *gosure.Client, petName string, position gosure.PetPositionWhere) {
	// Get pets to find the ID and current position
	pets, err := client.GetPets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching pets: %v\n", err)
		os.Exit(1)
	}

	var pet *gosure.Pet
	for i := range pets {
		if strings.EqualFold(pets[i].Name, petName) {
			pet = &pets[i]
			break
		}
	}

	if pet == nil {
		fmt.Fprintf(os.Stderr, "Pet not found: %s\n", petName)
		fmt.Fprintln(os.Stderr, "Available pets:")
		for _, p := range pets {
			fmt.Fprintf(os.Stderr, "  - %s\n", p.Name)
		}
		os.Exit(1)
	}

	// Check current position
	currentPos := getCurrentPosition(pet)
	if currentPos != nil && *currentPos == position {
		fmt.Printf("%s is already %s\n", pet.Name, position)
		return
	}

	_, err = client.SetPetPosition(pet.ID, position)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error setting position: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("%s is now %s\n", pet.Name, position)
}

func getCurrentPosition(pet *gosure.Pet) *gosure.PetPositionWhere {
	if pet.Position != nil && pet.Position.Where != nil {
		return pet.Position.Where
	}
	if pet.Status != nil && pet.Status.Activity != nil && pet.Status.Activity.Where != nil {
		return pet.Status.Activity.Where
	}
	return nil
}

func printStatus(d *gosure.Dashboard) {
	fmt.Println("=== SureFlap Status ===")
	fmt.Println()

	// Print households
	for _, h := range d.Households {
		fmt.Printf("Household: %s\n", h.Name)
		if h.Timezone != nil {
			fmt.Printf("  Timezone: %s\n", h.Timezone.Timezone)
		}
		fmt.Println()
	}

	// Print devices
	fmt.Println("--- Devices ---")
	for _, device := range d.Devices {
		printDevice(device, 0)
	}
	fmt.Println()

	// Print pets
	fmt.Println("--- Pets ---")
	for _, pet := range d.Pets {
		printPet(pet)
	}
}

func printDevice(device gosure.Device, indent int) {
	prefix := strings.Repeat("  ", indent)
	deviceType := gosure.DeviceType(device.ProductID)

	fmt.Printf("%s%s (%s)\n", prefix, device.Name, deviceType)

	if device.SerialNumber != "" {
		fmt.Printf("%s  Serial: %s\n", prefix, device.SerialNumber)
	}

	// Show status if available
	if device.Status != nil {
		if device.Status.Online != nil {
			status := "Offline"
			if *device.Status.Online {
				status = "Online"
			}
			fmt.Printf("%s  Status: %s\n", prefix, status)
		}
		if device.Status.Battery != nil {
			fmt.Printf("%s  Battery: %.0f%%\n", prefix, *device.Status.Battery)
		}
		if device.Status.Signal != nil {
			if device.Status.Signal.DeviceRSSI != nil {
				fmt.Printf("%s  Signal: %.0f dBm\n", prefix, *device.Status.Signal.DeviceRSSI)
			}
		}
	}

	// Show lock status for cat flaps/pet doors (prefer status over control)
	var lockShown bool
	if device.Status != nil && device.Status.Locking != nil && device.Status.Locking.Mode != nil {
		lockMode := gosure.LockMode(*device.Status.Locking.Mode)
		fmt.Printf("%s  Lock: %s\n", prefix, lockMode)
		lockShown = true
	}
	if !lockShown && device.Control != nil && device.Control.Locking != nil {
		lockMode := gosure.LockMode(*device.Control.Locking)
		fmt.Printf("%s  Lock: %s\n", prefix, lockMode)
	}

	// Print child devices (connected to hub)
	for _, child := range device.Children {
		printDevice(child, indent+1)
	}
}

func printPet(pet gosure.Pet) {
	fmt.Printf("%s\n", pet.Name)

	// Show position
	var position *gosure.PetPosition
	if pet.Position != nil {
		position = pet.Position
	} else if pet.Status != nil && pet.Status.Activity != nil {
		position = pet.Status.Activity
	}

	if position != nil && position.Where != nil {
		location := gosure.PetPositionWhere(*position.Where)
		fmt.Printf("  Location: %s\n", location)
		if position.Since != nil {
			duration := time.Since(*position.Since)
			fmt.Printf("  Since: %s (%s)\n", position.Since.Format("15:04"), formatDuration(duration))
		}
	} else {
		fmt.Printf("  Location: Unknown\n")
	}
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		hours := int(d.Hours())
		mins := int(d.Minutes()) % 60
		if mins > 0 {
			return fmt.Sprintf("%dh %dm ago", hours, mins)
		}
		return fmt.Sprintf("%dh ago", hours)
	}
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	return fmt.Sprintf("%dd %dh ago", days, hours)
}
