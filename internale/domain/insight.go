package domain

// Insight представляет результат интеллектуального анализа.
// Формируется AI и возвращается пользователю.
type Insight struct {
	Summary               string           // Текстовое резюме месяца
	RiskLevel             string           // Уровень финансового риска
	KeyProblems           []string         // Основные выявленные проблемы
	Recommendations       []string         // Рекомендации по оптимизации
	SuggestedReallocation map[string]Money // Перераспределение бюджета по категориям
	SavingsOpportunity    Money            // Потенциальная экономия
}
