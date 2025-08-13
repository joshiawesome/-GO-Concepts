package io

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go-practice/types"
)

func OutputText(text string) {

	fmt.Println(text)
	// fmt.Printf("the prices are: %d\n", pricesCount)
}

func ReadInput[T any]() T {

	var input T
	/**
	 * 'Scan' stops reading when it encounters a whitespace.
	 * 'Scanf' can be used for string formatting.
	 */
	fmt.Scan(&input)
	return input
}

func ReadNumberInput[T types.Number]() (T, error) {
	var zero T

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')

	if err != nil {
		return zero, err
	}

	input = strings.TrimSpace(input)

	var result T

	getError := func(message string) error {
		return errors.New(message)
	}

	switch any(zero).(type) {
	case int:
		parsedInt, err := strconv.Atoi(input)

		if err != nil {
			return zero, getError("please enter a valid integer")
		}

		result = T(parsedInt)

	case float64:
		parsedFloat, err := strconv.ParseFloat(input, 64)

		if err != nil {
			return zero, getError("please enter a valid float")
		}

		result = T(parsedFloat)
	}

	return result, nil
}
