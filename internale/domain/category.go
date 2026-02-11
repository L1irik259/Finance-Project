package domain

import "github.com/google/uuid"

// CategoryType определяет тип категории — доход или расход.
type CategoryType string

const (
	CategoryExpense CategoryType = "expense"
	CategoryIncome  CategoryType = "income"
)

// EssentialLevel описывает обязательность траты.
// Нужен для анализа структуры бюджета.
type EssentialLevel string

const (
	Essential    EssentialLevel = "essential"     // Жизненно необходимые траты
	NonEssential EssentialLevel = "non_essential" // Необязательные траты
	Investment   EssentialLevel = "investment"    // Инвестиции
)

// RiskLevel определяет уровень финансового риска категории.
// Используется в оценке перерасхода и поведенческом анализе.
type RiskLevel string

const (
	LowRisk    RiskLevel = "low"
	MediumRisk RiskLevel = "medium"
	HighRisk   RiskLevel = "high"
)

// Category описывает тип финансовой операции.
// Используется для нормализации транзакций и аналитики.
type Category struct {
	ID             uuid.UUID      // Уникальный идентификатор
	Name           string         // Отображаемое имя ("Супермаркеты")
	Code           string         // Системный код ("groceries")
	Type           CategoryType   // Доход или расход
	Essential      EssentialLevel // Уровень обязательности
	Risk           RiskLevel      // Уровень риска
	MCCCodes       []string       // MCC-коды для авто-распознавания
	IsSubscription bool           // Является ли категория подпиской
}
