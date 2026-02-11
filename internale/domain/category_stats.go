package domain

// CategoryStat представляет агрегированную статистику по категории.
// Используется для визуализации и AI-анализа.
type CategoryStat struct {
	Category          Category // Категория
	TotalAmount       Money    // Общая сумма расходов
	PercentageOfTotal float64  // Доля от общего расхода
	TransactionsCount int      // Количество операций
}
