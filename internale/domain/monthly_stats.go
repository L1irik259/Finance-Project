package domain

// MonthlyStats содержит агрегированную статистику за месяц.
// Формируется аналитическим слоем перед отправкой в AI.
type MonthlyStats struct {
	TotalIncome   Money          // Общий доход
	TotalExpenses Money          // Общий расход
	NetBalance    Money          // Разница доходов и расходов
	CashbackTotal Money          // Общий кэшбэк
	DailyAverage  Money          // Средний расход в день
	TopCategories []CategoryStat // Топ категорий по расходам
}
