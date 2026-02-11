package domain

// RiskAssessment отражает уровень финансовой устойчивости пользователя.
// Используется для предупреждений о перерасходе.
type RiskAssessment struct {
	OverspendingScore  float64 // Оценка риска перерасхода (0-100)
	BudgetUsagePercent float64 // Процент использования бюджета
	SavingsRate        float64 // Процент дохода, откладываемый в накопления
	BurnRate           Money   // Средний темп расходования средств
}
