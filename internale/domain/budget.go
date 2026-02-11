package domain

import "github.com/google/uuid"

// Budget представляет финансовый лимит пользователя на месяц.
// Используется для оценки перерасхода и построения AI-рекомендаций.
type Budget struct {
	UserID            uuid.UUID        // Владелец бюджета
	MonthlyLimit      Money            // Общий лимит на месяц
	CategoryLimits    map[string]Money // Лимиты по категориям (ключ = Category.Code)
	CurrentMonthSpent Money            // Фактический расход за текущий месяц
}
