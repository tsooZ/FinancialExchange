package modifiers

import (
	"financialExchange/enum"
)

func Mutate(quantity float64) func(orderSell, orderBuy *enum.Order) error {
	return func(orderSell, orderBuy *enum.Order) error {
		orderSell.Fill(quantity)
		orderBuy.Fill(quantity)
		return nil
	}
}

// ModifierForOrder обновляет объём и статус одиночной заявки
func ModifierForOrder(quantity float64) func(enum.Order) enum.Order {
	return func(order enum.Order) enum.Order {
		order.Fill(quantity)
		return order
	}
}
