// Package domain — типы и доменные ошибки Optimization Service.
package domain

import (
	"errors"
	"time"
)

// Ошибки домена.
var (
	ErrNotFound     = errors.New("запуск не найден")
	ErrInvalidInput = errors.New("некорректные входные данные")
	ErrEmptyBasket  = errors.New("корзина пуста")
	ErrNoCandidates = errors.New("нет кандидатов для замены")
	ErrUpstreamDown = errors.New("внутренний сервис недоступен")
)

// Режимы оптимизации.
const (
	ModeEconomy        = "economy"         // Экономия
	ModeBalance        = "balance"         // Баланс
	ModeLight          = "light"           // Лёгкая корзина
	ModeZeroWaste      = "zero_waste"      // Разумное потребление
	ModeFavoriteBrands = "favorite_brands" // Любимые бренды
	ModeSocial         = "social"          // Социальная корзина
	ModeCustom         = "custom"          // Своя реальность
)

// ValidMode проверяет поддерживаемый режим.
func ValidMode(m string) bool {
	switch m {
	case ModeEconomy, ModeBalance, ModeLight, ModeZeroWaste,
		ModeFavoriteBrands, ModeSocial, ModeCustom:
		return true
	}
	return false
}

// ModeTitle — человекочитаемое название режима.
func ModeTitle(m string) string {
	switch m {
	case ModeEconomy:
		return "Экономия"
	case ModeBalance:
		return "Баланс"
	case ModeLight:
		return "Лёгкая корзина"
	case ModeZeroWaste:
		return "Разумное потребление"
	case ModeFavoriteBrands:
		return "Любимые бренды"
	case ModeSocial:
		return "Социальная корзина"
	case ModeCustom:
		return "Своя реальность"
	}
	return m
}

// Constraints — пользовательские ограничения алгоритма.
type Constraints struct {
	// MaxBudgetKopecks — ограничение бюджета (0 — не задано).
	MaxBudgetKopecks int `json:"max_budget_kopecks"`
	// MaxWeightG — ограничение по весу в граммах (0 — не задано).
	MaxWeightG int `json:"max_weight_g"`
	// KeepBrands — бренды, которые нельзя менять.
	KeepBrands []string `json:"keep_brands"`
	// ExcludePurposes — назначения товаров, которые нельзя заменять.
	ExcludePurposes []string `json:"exclude_purposes"`
	// MaxSubstitutionPct — максимум позиций (в %), которые можно заменить.
	MaxSubstitutionPct int `json:"max_substitution_pct"`
	// MinQtyPreserved — нельзя уменьшать количество позиций.
	MinQtyPreserved bool `json:"min_qty_preserved"`
	// LockedProductIDs — товары, защищённые от замены.
	LockedProductIDs []string `json:"locked_product_ids"`
	// RequiredCategories — обязательные категории (режим «Социальная корзина»).
	RequiredCategories []string `json:"required_categories,omitempty"`
	// RecipientCount is the number of identical sets in a social plan.
	RecipientCount int `json:"recipient_count,omitempty"`
}

// Normalize приводит ограничения к значениям по умолчанию.
func (c *Constraints) Normalize() {
	if c.MaxSubstitutionPct <= 0 || c.MaxSubstitutionPct > 100 {
		c.MaxSubstitutionPct = 100
	}
}

// Request — входной запрос оптимизации.
type Request struct {
	BasketID       string      `json:"basket_id"`
	Mode           string      `json:"mode"`
	Goal           string      `json:"goal"`
	Constraints    Constraints `json:"constraints"`
	CandidateLimit int         `json:"candidate_limit"`
}

// Product — товар, позиция корзины или кандидат на замену.
type Product struct {
	ProductID    string `json:"product_id"`
	Name         string `json:"name"`
	Brand        string `json:"brand"`
	CategoryID   string `json:"category_id"`
	Purpose      string `json:"purpose"`
	PriceKopecks int    `json:"price_kopecks"`
	WeightG      int    `json:"weight_g"`
	VolumeML     int    `json:"volume_ml"`
	ImageURL     string `json:"image_url,omitempty"`
	Barcode      string `json:"barcode,omitempty"`
}

// UnitKopecks — цена за грамм (для сопоставимости и удельной стоимости).
func (p Product) UnitKopecks() float64 {
	w := p.WeightG
	if w <= 0 {
		w = p.VolumeML
	}
	if w <= 0 {
		return float64(p.PriceKopecks)
	}
	return float64(p.PriceKopecks) / float64(w)
}

// WeightOrVolume — вес с подменой объёма, если веса нет.
func (p Product) WeightOrVolume() int {
	if p.WeightG > 0 {
		return p.WeightG
	}
	return p.VolumeML
}

// BasketItem — позиция исходной корзины.
type BasketItem struct {
	ID               string  `json:"id"`
	ProductID        string  `json:"product_id"`
	Name             string  `json:"name"`
	Brand            string  `json:"brand"`
	Qty              float64 `json:"qty"`
	UnitPriceKopecks *int    `json:"unit_price_kopecks"`
	WeightG          *int    `json:"weight_g"`
	Locked           bool    `json:"locked"`
}

// Variant — одна версия корзины (двойник).
type Variant struct {
	Key               string        `json:"key"`
	Title             string        `json:"title"`
	TotalKopecks      int           `json:"total_kopecks"`
	SavingsKopecks    int           `json:"savings_kopecks"`
	SavingsPct        float64       `json:"savings_pct"`
	WeightG           int           `json:"weight_g"`
	ItemsCount        float64       `json:"items_count"`
	PositionsCount    int           `json:"positions_count"`
	ReplacementsCount int           `json:"replacements_count"`
	Items             []VariantItem `json:"items"`
	Replacements      []Replacement `json:"replacements,omitempty"`
	ConstraintsOK     bool          `json:"constraints_ok"`
	Notes             []string      `json:"notes,omitempty"`
	Coverage          *Coverage     `json:"coverage,omitempty"`
}

// Coverage describes the cost of putting together identical product sets.
type Coverage struct {
	Requested        int `json:"requested"`
	Sets             int `json:"sets"`
	CostKopecks      int `json:"cost_kopecks"`
	RemainingKopecks int `json:"remaining_kopecks"`
}

// VariantItem — позиция внутри варианта.
type VariantItem struct {
	BasketItemID     string   `json:"basket_item_id"`
	ProductID        string   `json:"product_id"`
	Name             string   `json:"name"`
	Brand            string   `json:"brand"`
	Qty              float64  `json:"qty"`
	UnitPriceKopecks *int     `json:"unit_price_kopecks"`
	WeightG          int      `json:"weight_g"`
	Locked           bool     `json:"locked"`
	ReplacedFrom     *Product `json:"replaced_from,omitempty"`
	Reason           string   `json:"reason,omitempty"`
}

// Replacement — описание одной замены с объяснением.
type Replacement struct {
	BasketItemID   string `json:"basket_item_id"`
	FromProductID  string `json:"from_product_id"`
	ToProductID    string `json:"to_product_id"`
	FromName       string `json:"from_name"`
	ToName         string `json:"to_name"`
	SavingsKopecks int    `json:"savings_kopecks"`
	WeightDeltaG   int    `json:"weight_delta_g"`
	Reason         string `json:"reason"`
}

// Tradeoff — компромисс между вариантами.
type Tradeoff struct {
	Axis  string `json:"axis"`  // cost | weight | coverage | waste
	Delta int    `json:"delta"` // в единицах оси (копейки/граммы/проценты)
	Note  string `json:"note"`
}

// Totals — сводные показатели исходной корзины.
type Totals struct {
	TotalKopecks   int     `json:"total_kopecks"`
	WeightG        int     `json:"weight_g"`
	ItemsCount     float64 `json:"items_count"`
	PositionsCount int     `json:"positions_count"`
}

// Run — результат запуска алгоритма.
type Run struct {
	ID          string      `json:"id"`
	UserID      string      `json:"user_id"`
	BasketID    string      `json:"basket_id"`
	Mode        string      `json:"mode"`
	Status      string      `json:"status"` // ok | partial | infeasible
	Original    Totals      `json:"original"`
	Variants    []Variant   `json:"variants"`
	Tradeoffs   []Tradeoff  `json:"tradeoffs,omitempty"`
	Unfulfilled []string    `json:"unfulfilled,omitempty"`
	Goal        string      `json:"goal,omitempty"`
	Constraints Constraints `json:"constraints"`
	CreatedAt   time.Time   `json:"created_at"`
}

// SavedVariant — сохранённый пользователем вариант.
type SavedVariant struct {
	ID         string    `json:"id"`
	RunID      string    `json:"run_id"`
	Label      string    `json:"label"`
	VariantKey string    `json:"variant_key"`
	Variant    Variant   `json:"variant"`
	CreatedAt  time.Time `json:"created_at"`
}
