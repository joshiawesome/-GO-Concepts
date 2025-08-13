package calculator

import (
	"errors"
	"fmt"
	"strconv"

	"go-practice/constants"
	"go-practice/file"
	"go-practice/helpers"
	"go-practice/io"
	"go-practice/math"
	"go-practice/types"
)

func New() {
	getPrices()
	prices := parsePricesData()
	processedPrices := calculate(&prices)
	generateReport(&processedPrices)
	logReport()
}

func getPrices() {
	// infinite loop : keeps the application running.
	for {
		io.OutputText("Enter number of prices:")
		pricesCount, readNumberInputErr := io.ReadNumberInput[int]()

		if readNumberInputErr != nil {
			io.OutputText(readNumberInputErr.Error())
			continue
		}

		if pricesCount == 0 {
			err := errors.New("please enter a value greater than zero")
			io.OutputText(err.Error())
			continue
		}

		/**
		 * The following snippet creates a slice with a predefined size:
		 *
		 * snippet: var pricesSlice []int=[5]int{1,2,3,4,5}
		 */

		/**
		 * 'make' is used for memory management in Go - prevents unnecessary memory allocation.
		 * It's kind of like 'allocate/extend memory as needed' approach.
		 */

		/**
		 * The following snippet creates a slice with a size of pricesCount, and fills it with 0s.
		 * So we have to override the default value of 0 with the actual price like this:
		 * pricesSlice[i] = price
		 *
		 * snippet: var pricesSlice []int = make([]int, pricesCount)
		 * [0,0] -> [0,0,1,2]
		 */

		/**
		 * The following snippet creates a slice with length of 0 and capacity of pricesCount.
		 * In this case we can use append like:
		 * pricesSlice = append(pricesSlice, price)
		 *
		 * snippet: var pricesSlice []int = make([]int, 0, pricesCount)
		 * [] -> extend up to capacity [ , , ]
		 */

		var pricesString string

		io.OutputText("Enter prices:")
		for range pricesCount {
			// infinite loop : keeps the loop running until a number is entered.
			for {
				price, readNumberInputErr := io.ReadNumberInput[float64]()

				if readNumberInputErr != nil {
					io.OutputText(readNumberInputErr.Error())
					continue
				}

				if pricesString == "" {
					// 'Sprintf' is used to format a string.
					pricesString = fmt.Sprintf("%v", price)
				} else {
					pricesString += fmt.Sprintf(",%v", price)
				}

				break
			}
		}

		writeToFileErr := file.WriteToFile(constants.PRICES_FILE_NAME, pricesString)

		if writeToFileErr != nil {
			io.OutputText(writeToFileErr.Error())
			continue
		}

		break
	}
}

func parsePricesData() []float64 {
	/**
	 * const is only for compile-time constants (numbers, strings, booleans, etc.),
	 * not for slices, maps, arrays, or structs which are runtime values.
	 */
	var prices []float64 = []float64{}

	pricesString, readFromFileErr := file.ReadFromFile(constants.PRICES_FILE_NAME)

	if readFromFileErr != nil {
		io.OutputText(readFromFileErr.Error())
		return prices
	}

	var stringPricesSlice []string = helpers.SplitString(pricesString, ",")

	for _, priceString := range stringPricesSlice {

		price, _ := strconv.ParseFloat(priceString, 64)
		prices = append(prices, price)
	}

	return prices

}

func calculate(prices *[]float64) []types.Price {
	dereferencedPrices := *prices

	fmt.Println(dereferencedPrices, constants.TAX_RATES)

	var processedPrices []types.Price = []types.Price{}

	for _, price := range dereferencedPrices {

		taxes := []types.TaxConfig{}

		for _, taxRate := range constants.TAX_RATES {
			taxedPrice := float64(price) * (1 + float64(taxRate)/100)

			taxConfig := types.TaxConfig{TaxRate: taxRate, TaxedPrice: math.RoundToDecimalPlaces(taxedPrice, 2)}

			taxes = append(taxes, taxConfig)
		}

		priceConfig := types.Price{OriginalPrice: price, TaxConfig: taxes}
		priceConfig.Display()

		processedPrices = append(processedPrices, priceConfig)
	}

	// %+v is used to print the struct with field names.
	// fmt.Printf("%+v\n", processedPrices)

	return processedPrices

}

func generateReport(processPrices *[]types.Price) {

	dereferencedProcessedPrices := *processPrices

	writeJsonToFileErr := file.WriteJsonToFile(constants.TAXED_PRICES_FILE_NAME, dereferencedProcessedPrices)

	if writeJsonToFileErr != nil {
		io.OutputText(writeJsonToFileErr.Error())
	}

}

func logReport() {

	data, readJsonFromFileErr := file.ReadJsonFromFile[[]types.Price](constants.TAXED_PRICES_FILE_NAME)

	if readJsonFromFileErr != nil {
		io.OutputText(readJsonFromFileErr.Error())
	}

	fmt.Printf("%+v\n", data)

}
