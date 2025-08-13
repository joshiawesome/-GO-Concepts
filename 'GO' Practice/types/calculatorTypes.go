package types

import "fmt"

/**
 *  An interface in Go is a type that defines the following:
 *
 *  types
 *  Underlying types with ~
 *  Methods (zero or more)
 */
type Display interface {
	Display()
}

/**
 *  Struct tags are used to provide additional metadata about the struct fields.
 *  In this case, we are using the 'json' tag to specify the name of the field in the JSON output.
 */
type TaxConfig struct {
	TaxRate    int     `json:"tax_rate"`
	TaxedPrice float64 `json:"taxed_price"`
}

type Price struct {
	OriginalPrice float64     `json:"original_price"`
	TaxConfig     []TaxConfig `json:"tax_config"`
}

/**
 *
 *  The following function is also known as reciever function.
 *  Arguments can be passed if needed when calling the Display function like:
 *  priceConfig.Display("hello").
 *
 *  The interface 'Display' is implemented by the 'Price' struct.
 */
func (priceConfig Price) Display() {
	OriginalPrice, TaxConfig := priceConfig.OriginalPrice, priceConfig.TaxConfig

	fmt.Printf("Original Price: %.2f\n\n", OriginalPrice)

	taxesCount := len(TaxConfig)

	for index, taxConfig := range TaxConfig {
		fmt.Printf("Tax Rate: %d\n", taxConfig.TaxRate)
		fmt.Printf("Taxed Price: %.2f\n", taxConfig.TaxedPrice)

		if index == taxesCount-1 {
			fmt.Println()
		}
	}
}
