package matching

import (
	"errors"
)

var (
	ErrSymbol = errors.New("Сделка не может быть осуществлена в связи несовпадением валют")
	ErrInactiveOrder = errors.New("Заявка не может быть исполнена, так как она уже закрыта")
	ErrPriceNotCrossed = errors.New("Заявка не может быть исполнена, так как цена не пересеклась")
	ErrNothingToFill = errors.New("Remaining слишком мало для исполнения сделки")
)