package main

import (
	"encoding/json"
	"fmt"

	"challenge-refactor/ids"
	"challenge-refactor/internal/challenge_registry"
	"challenge-refactor/internal/collector_registry"
	"challenge-refactor/pkg/models"
	"challenge-refactor/pkg/valengine/valtask"
)

func main() {
	fmt.Println("=== Challenge Registration System - Example Usage ===")
	fmt.Println()

	// EXPLICIT REGISTRATION (replaces init() magic)

	challenge_registry.RegisterAllChallenges()
	collector_registry.RegisterAllCollectors()

	// Show registered challenges

	fmt.Println("Registered Challenges:")
	for _, id := range challenge_registry.GetChallengeRegistry().GetAllIDs() {
		c, _ := challenge_registry.GetChallengeRegistry().GetChallenge(id)
		fmt.Printf("  - %s (%s)\n", c.ID, c.Category)
	}
	fmt.Println()

	// Show registered collectors

	fmt.Println("Registered Collectors:")
	for _, id := range collector_registry.GetCollectorRegistry().GetAllIDs() {
		c, _ := collector_registry.GetCollectorRegistry().GetCollector(id)
		fmt.Printf("  - %s\n", c.ID)
	}
	fmt.Println()

	challenge := createExampleChallenge()
	payload := createExamplePayload()

	fmt.Println("=== Simulating Validation ===")
	fmt.Println()

	task := valtask.NewValtask(challenge, payload)

	//String-based access (old)

	fmt.Println("Current Implementation (string-based):")

	if task.IsBotDetected("navigator_webdriver") {
		fmt.Println("  BOT DETECTED: navigator_webdriver = true")
	} else {
		fmt.Println("  navigator_webdriver = false (not a bot)")
	}

	if task.IsBotDetected("phantom_check") {
		fmt.Println("  BOT DETECTED: phantom_check = true")
	} else {
		fmt.Println("  phantom_check = false")
	}

	width, ok := task.GetCollectorField("screen_data", "width")
	if ok {
		fmt.Printf("  screen_data.width = %v\n", width)
	}

	fmt.Println()

	//Type-safe access (new)

	fmt.Println("New Implementation (type-safe):")

	accessor := valtask.NewFieldAccessor(payload, challenge)

	if accessor.IsBotDetected(ids.ChallengeNavigatorWebdriver) {
		fmt.Println("  BOT DETECTED (type-safe): navigator_webdriver = true")
	} else {
		fmt.Println("  navigator_webdriver = false (type-safe)")
	}

	orientationType, ok := accessor.GetField(
		ids.CollectorScreen,
		ids.Screen.Orientation().Type(),
	)
	if ok {
		fmt.Printf("  screen_data.orientation.type = %v\n", orientationType)
	}

	fmt.Println()

	fmt.Println("=== Raw Payload (what browser sends) ===")
	payloadJSON, _ := json.MarshalIndent(payload, "", "  ")
	fmt.Println(string(payloadJSON))
}

func createExampleChallenge() *models.Challenge {
	return &models.Challenge{
		SessionID: "session-123",
		Details: models.ChallengeDetails{
			ChallengeKeys: []models.ChallengeKey{
				{ID: "navigator_webdriver", DynamicID: "a1b2c3d4"},
				{ID: "phantom_check", DynamicID: "e5f6g7h8"},
				{ID: "screen_data", DynamicID: "x9y8z7w6"},
				{ID: "navigator_data", DynamicID: "m3n4o5p6"},
			},
			FieldMappings: map[string]map[string]string{
				"screen_data": {
					"kj82nx": "width",
					"pm47ql": "height",
					"zt93vb": "colorDepth",
					"hy61wr": "orientation",
					"cx28df": "orientation.type",
					"bg95mk": "orientation.angle",
				},
				"navigator_data": {
					"qw73er": "userAgent",
					"ty91ui": "language",
					"op45as": "languages",
					"df67gh": "platform",
					"jk12lz": "hardwareConcurrency",
					"xc89vb": "plugins",
					"nm34qp": "name",
					"we56rt": "description",
					"yu78io": "filename",
				},
			},
		},
	}
}

func createExamplePayload() models.ChallengePayload {
	return models.ChallengePayload{
		"a1b2c3d4": false,
		"e5f6g7h8": true,

		"x9y8z7w6": map[string]any{
			"kj82nx": 1920,
			"pm47ql": 1080,
			"zt93vb": 24,
			"hy61wr": map[string]any{
				"cx28df": "landscape-primary",
				"bg95mk": 0,
			},
		},
		"m3n4o5p6": map[string]any{
			"qw73er": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
			"ty91ui": "en-US",
			"op45as": []any{"en-US", "en"},
			"df67gh": "MacIntel",
			"jk12lz": 8,
			"xc89vb": []any{
				map[string]any{
					"nm34qp": "PDF Viewer",
					"we56rt": "Portable Document Format",
					"yu78io": "internal-pdf-viewer",
				},
			},
		},
	}
}
