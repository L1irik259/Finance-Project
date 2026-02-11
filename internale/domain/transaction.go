package domain

import (
	"time"

	"github.com/google/uuid"
)

// Transaction описывает одну финансовую операцию пользователя.
// Это центральная сущность всей системы.
type Transaction struct {
	ID           uuid.UUID // Уникальный идентификатор операции
	UserID       uuid.UUID // Владелец операции
	OperationAt  time.Time // Дата операции
	PaymentAt    time.Time // Дата фактического платежа
	CardMask     string    // Маска карты (*9493)
	Status       string    // Статус (OK, Declined и т.д.)
	Amount       Money     // Сумма операции
	Cashback     Money     // Начисленный кэшбэк
	Category     Category  // Категория операции
	MCC          string    // MCC код операции
	Description  string    // Описание операции (например: "Магнит")
	Bonuses      Money     // Бонусы или баллы
	RoundUpValue Money     // Сумма округления (если есть)
}
