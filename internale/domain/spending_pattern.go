package domain

// SpendingPattern описывает поведенческую модель расходов пользователя.
// Используется для выявления привычек и регулярных трат.
type SpendingPattern struct {
	FrequentCategories   []string // Часто используемые категории
	SubscriptionPatterns []string // Предположительные подписки
	WeekendSpendingRatio float64  // Доля трат в выходные
	ImpulseScore         float64  // Индекс импульсивных покупок (0-100)
}
