package main

import (
	"fmt"

	"github.com/techieEddybit/eddybits_backend/database"
)

func main() {
	fmt.Println("Starting IOT data seeding...")
	database.SeedDatabase()
	fmt.Println("✅ IOT data seeding completed!")
}
