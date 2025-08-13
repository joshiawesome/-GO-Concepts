package file

import (
	"encoding/json"
	"fmt"
	"os"
)

func WriteToFile(fileName string, data string) error {
	// '0644' means that the file provides read and write permissions to the owner, and read-only permissions to others.
	err := os.WriteFile(fileName, []byte(data), 0644)

	return err
}

func ReadFromFile(fileName string) (string, error) {

	data, err := os.ReadFile(fileName)

	return string(data), err
}

func WriteJsonToFile[T any](fileName string, data T) error {

	jsonData, err := json.MarshalIndent(data, "", "  ")

	if err != nil {
		fmt.Println("Error marshaling JSON:", err)
		return err
	}

	return WriteToFile(fileName, string(jsonData))
}

func ReadJsonFromFile[T any](fileName string) (T, error) {
	var data T

	jsonData, err := ReadFromFile(fileName)

	if err != nil {
		fmt.Println("Error reading file:", err)
		return data, err
	}

	err = json.Unmarshal([]byte(jsonData), &data)

	if err != nil {
		return data, err
	}

	return data, nil
}
