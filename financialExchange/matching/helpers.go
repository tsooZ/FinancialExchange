package matching

import (
	"financialExchange/enum"
)
const eps = 1e-9

func CanMatch(sellOrder, buyOrder *enum.Order) error {
	if buyOrder.Symbol != sellOrder.Symbol {
		return ErrSymbol
	}
	if !buyOrder.IsActive() || !sellOrder.IsActive() {
		return ErrInactiveOrder
	}
	if buyOrder.Price < sellOrder.Price {
		return ErrPriceNotCrossed
	}
	if sellOrder.Remaining() <= eps || buyOrder.Remaining() <= eps {
		return ErrNothingToFill
	}
	return nil
}