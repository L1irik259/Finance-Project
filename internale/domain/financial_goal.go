package domain

import (
	"time"

	"github.com/google/uuid"
)

// FinancialGoal описывает цель накопления пользователя.
// Используется AI для построения персонализированных рекомендаций.
type FinancialGoal struct {
	ID           uuid.UUID // Уникальный идентификатор цели
	UserID       uuid.UUID // Владелец цели
	Title        string    // Название цели ("Накопить на отпуск")
	TargetAmount Money     // Целевая сумма
	CurrentSaved Money     // Уже накопленная сумма
	Deadline     time.Time // Срок достижения цели
}
