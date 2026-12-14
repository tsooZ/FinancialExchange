package main

import (
	"financialExchange/enum"
	"financialExchange/matching"
	"financialExchange/modifiers"
	storage "financialExchange/store"
	"github.com/google/uuid"
	"log/slog"
	"os"
	"time"
)

func main() {
	options := slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	handler := slog.NewJSONHandler(os.Stdout, &options)
	logger := slog.New(handler)

	orderBook := storage.NewStore[uuid.UUID, enum.Order](100)
	tradeStore := storage.NewStore[uuid.UUID, enum.Trade](100)

	uuidOrder1 := uuid.New()
	uuidOrder2 := uuid.New()

	now := time.Now().UTC()

	orderBuy := enum.Order{
		ID:        uuidOrder1,
		TraderID:  uuid.New(),
		Side:      enum.SideBuy,
		Type:      enum.OrderTypeLimit,
		Symbol:    "BTC-RUB",
		Price:     10000.0,
		Quantity:  2.00,
		Filled:    0.00,
		Status:    enum.OrderStatusNew,
		CreatedAt: now,
		UpdatedAt: now,
	}

	orderSell := enum.Order{
		ID:        uuidOrder2,
		TraderID:  uuid.New(),
		Side:      enum.SideSell,
		Type:      enum.OrderTypeLimit,
		Symbol:    "BTC-RUB",
		Price:     9800.0,
		Quantity:  2.00,
		Filled:    0.00,
		Status:    enum.OrderStatusNew,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Дополнительная пара с непересекающимися ценами для проверки отказа
	buyLowID := uuid.New()
	sellHighID := uuid.New()
	orderLowBuy := enum.Order{
		ID:        buyLowID,
		TraderID:  uuid.New(),
		Side:      enum.SideBuy,
		Type:      enum.OrderTypeLimit,
		Symbol:    "BTC-RUB",
		Price:     9000.0,
		Quantity:  1.0,
		Status:    enum.OrderStatusNew,
		CreatedAt: now,
		UpdatedAt: now,
	}
	orderHighSell := enum.Order{
		ID:        sellHighID,
		TraderID:  uuid.New(),
		Side:      enum.SideSell,
		Type:      enum.OrderTypeLimit,
		Symbol:    "BTC-RUB",
		Price:     9500.0,
		Quantity:  1.0,
		Status:    enum.OrderStatusNew,
		CreatedAt: now,
		UpdatedAt: now,
	}

	logger.Info("Заявки созданы", "buy_order", orderBuy, "sell_order", orderSell)
	orderBook.Put(uuidOrder1, orderBuy)
	orderBook.Put(uuidOrder2, orderSell)
	orderBook.Put(buyLowID, orderLowBuy)
	orderBook.Put(sellHighID, orderHighSell)

	// 1. Несовпадение цен
	matchOrders(orderBook, tradeStore, buyLowID, sellHighID, logger)
	// 2. Несуществующие заявки
	matchOrders(orderBook, tradeStore, uuid.New(), uuid.New(), logger)
	// 3. Успешная сделка
	matchOrders(orderBook, tradeStore, orderBuy.ID, orderSell.ID, logger)
}

func matchOrders(orderBook *storage.Store[uuid.UUID, enum.Order], tradeStore *storage.Store[uuid.UUID, enum.Trade], buyID, sellID uuid.UUID, logger *slog.Logger) {
	buyOrder, buyOk := orderBook.Get(buyID)
	sellOrder, sellOk := orderBook.Get(sellID)

	if !buyOk || !sellOk {
		logger.Error("Возникли ошибки с поиском заказов в хранилище")
		return
	}

	errCanMatch := matching.CanMatch(&sellOrder, &buyOrder)
	if errCanMatch != nil {
		logger.Error("Матчинг сделки не удался", "Error", errCanMatch)
		return
	}

	quantityTrade := min(buyOrder.Remaining(), sellOrder.Remaining())

	errUpdatePair := orderBook.UpdatePair(sellID, buyID, modifiers.Mutate(quantityTrade))
	if errUpdatePair != nil {
		logger.Error("Matching невозможен", "Error", errUpdatePair)
		return
	}

	updatedBuyOrder, _ := orderBook.Get(buyID)
	updatedSellOrder, _ := orderBook.Get(sellID)

	logger.Info("Заявки обновлены", "buy_order", updatedBuyOrder, "sell_order", updatedSellOrder)

	// создаём запись о сделке
	trade := enum.Trade{
		ID:          uuid.New(),
		Symbol:      buyOrder.Symbol,
		BuyOrderID:  buyOrder.ID,
		SellOrderID: sellOrder.ID,
		BuyerID:     buyOrder.TraderID,
		SellerID:    sellOrder.TraderID,
		Price:       sellOrder.Price,
		Quantity:    quantityTrade,
		ExecutedAt:  time.Now().UTC(),
	}
	totalPrice := enum.RoundPrice(trade.Price * trade.Quantity)

	// сохраняем сделку в хранилище
	tradeStore.Put(trade.ID, trade)

	// логируем сделку и обновленные заявки
	logger.Info("Сделка успешно проведена",
		slog.Float64("totalPrice", totalPrice),
		slog.Any("trade", trade),
		slog.Any("buy_order", updatedBuyOrder),
		slog.Any("sell_order", updatedSellOrder),
	)
}
