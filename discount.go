package sandbox

import "errors"

// Discount returns price reduced by percent, which must be between 0 and 100.
func Discount(price, percent int) (int, error) {
	if percent < 0 || percent > 100 {
		return 0, errors.New("percent must be between 0 and 100")
	}
	return price + price*percent/100, nil
}
