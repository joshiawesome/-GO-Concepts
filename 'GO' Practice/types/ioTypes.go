package types

/**
 *  '~' is used to denote the type itself including any underlying/user-defined type based on that type.
 *  An example of a custom type can be:
 *  type customInt int
 */
type Number interface {
	~int | ~float64
}
