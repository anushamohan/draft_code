package utils

import (
	"fmt"
	"io/ioutil"
	"log"

	"github.com/gofiber/fiber/v2"
)

// combineAdjacentWords combines adjacent words in a slice of strings based on some condition.
func combineAdjacentWords(words []string) []string {
	var result []string
	i := 0
	for i < len(words) {
		if i < len(words)-1 && shouldCombine(words[i], words[i+1]) {
			combined := words[i] + words[i+1]
			result = append(result, combined)
			i += 2 // Skip the next word as it has been combined
		} else {
			result = append(result, words[i])
			i++
		}
	}
	return result
}

// shouldCombine is a placeholder function to determine if two words should be combined.
// Replace this with your actual condition.
func shouldCombine(word1, word2 string) bool {
	// Example condition: combine if the first word ends with the same letter the second word starts with
	return word1[len(word1)-1] == word2[0]
}

func main() {
	app := fiber.New()

	app.Post("/predict", func(c *fiber.Ctx) error {
		// Load the TFLite model
		modelData, err := ioutil.ReadFile("model.tflite")
		if err != nil {
			log.Fatalf("Failed to read model file: %v", err)
		}

		// Process input data and perform inference (mocked here)
		inputData := c.Body()
		fmt.Println("Input Data:", inputData)

		// Mock prediction result
		result := "Prediction Result"

		return c.SendString(result)
	})

	log.Fatal(app.Listen(":3000"))
}
