package algo

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/H04X4/parallel/services/optimization/internal/domain"
)

// parsedGoal — ограничения, извлечённые из пользовательской формулировки.
type parsedGoal struct {
	budgetKopecks    int
	weightG          int
	targetSavingsPct int
	minQtyPreserved  bool
	lockSubstrings   []string
	excludePurposes  []string
	notes            []string // нераспознанные фрагменты — честно сообщаем
}

var (
	reBudget    = regexp.MustCompile(`(?:уложись|укладывайся|вложись|бюджет|до)\D{0,20}?(\d[\d\s]*)\s*(?:руб|₽|р\.|\b)`)
	rePercent   = regexp.MustCompile(`дешевле\s+на\s+(\d+)\s*%`)
	reWeight    = regexp.MustCompile(`вес\s*(?:до|не\s*более|максимум)\s*(\d+(?:[.,]\d+)?)\s*(?:кг|kg)`)
	reKeepQty   = regexp.MustCompile(`сохрани\s+(?:количество|кол-во|объём|объем)|не\s+уменьшай\s+количество`)
	reNotChange = regexp.MustCompile(`(?:не\s*меняй|не\s*заменяй|оставь\s+как\s+есть)\s+([^,.;!?]+)`)
	reAnyDigit  = regexp.MustCompile(`\d`)
)

// Словарь соответствия формулировок назначениям товаров.
var purposeHints = map[string]string{
	"молочн":  "milk",
	"молок":   "milk",
	"хлеб":    "bread",
	"мясн":    "meat",
	"мясо":    "meat",
	"птиц":    "meat",
	"рыб":     "fish",
	"сыр":     "cheese",
	"йогурт":  "yogurt",
	"овощ":    "vegetable",
	"фрукт":   "fruit",
	"круп":    "grain",
	"гречк":   "grain",
	"макарон": "pasta",
	"напит":   "beverage",
	"кофе":    "coffee",
	"чай":     "tea",
	"снек":    "snack",
	"заморож": "frozen",
	"бытов":   "household",
	"гигиен":  "hygiene",
}

// parseGoal детерминированно преобразует текст цели в параметры алгоритма.
func parseGoal(goal string) parsedGoal {
	var p parsedGoal
	g := strings.ToLower(strings.TrimSpace(goal))
	if g == "" {
		return p
	}
	rest := g

	if m := rePercent.FindStringSubmatch(g); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && n <= 90 {
			p.targetSavingsPct = n
			rest = strings.ReplaceAll(rest, m[0], " ")
		}
	}
	if m := reWeight.FindStringSubmatch(g); m != nil {
		raw := strings.ReplaceAll(m[1], ",", ".")
		if f, err := strconv.ParseFloat(raw, 64); err == nil && f > 0 {
			p.weightG = int(f * 1000)
			rest = strings.ReplaceAll(rest, m[0], " ")
		}
	}
	if m := reBudget.FindStringSubmatch(g); m != nil {
		digits := strings.ReplaceAll(m[1], " ", "")
		if n, err := strconv.Atoi(digits); err == nil && n > 0 {
			p.budgetKopecks = n * 100
			rest = strings.ReplaceAll(rest, m[0], " ")
		}
	}
	if reKeepQty.MatchString(g) {
		p.minQtyPreserved = true
		rest = reKeepQty.ReplaceAllString(rest, " ")
	}
	if m := reNotChange.FindStringSubmatch(g); m != nil {
		phrase := strings.TrimSpace(m[1])
		if phrase != "" && !reAnyDigit.MatchString(phrase) {
			// Определим: назначение или конкретный товар.
			matched := false
			for hint, purpose := range purposeHints {
				if strings.Contains(phrase, hint) {
					p.excludePurposes = append(p.excludePurposes, purpose)
					matched = true
					break
				}
			}
			if !matched {
				p.lockSubstrings = append(p.lockSubstrings, phrase)
			}
			rest = strings.ReplaceAll(rest, m[0], " ")
		}
	}

	// Что осталось нераспознанным — сообщаем честно.
	leftover := strings.TrimSpace(strings.NewReplacer(
		",", " ", ".", " ", "!", " ", "?", " ", "но", " ", "и", " ", "сохрани", " ",
	).Replace(rest))
	leftover = strings.Join(strings.Fields(leftover), " ")
	if len(leftover) > 3 && !strings.Contains(leftover, "%") {
		// Отбрасываем служебные слова-остатки, оставляем только осмысленный хвост.
		words := strings.Fields(leftover)
		var meaningful []string
		for _, w := range words {
			if len(w) > 2 {
				meaningful = append(meaningful, w)
			}
		}
		if len(meaningful) >= 3 {
			p.notes = append(p.notes, fmt.Sprintf(
				"часть формулировки не была распознана и не повлияла на расчёт: %q",
				strings.Join(meaningful, " ")))
		}
	}
	if goal != "" && p.targetSavingsPct == 0 && p.budgetKopecks == 0 &&
		p.weightG == 0 && len(p.lockSubstrings) == 0 && len(p.excludePurposes) == 0 &&
		!p.minQtyPreserved {
		p.notes = append(p.notes,
			"цель не распознана алгоритмом — применён стандартный режим экономии")
	}
	return p
}

// applyParsed переносит распознанные ограничения в контекст расчёта.
// Работает по исходным позициям корзины — до построения вариантов.
func applyParsed(c *domain.Constraints, p parsedGoal, items []domain.BasketItem) {
	if p.budgetKopecks > 0 {
		c.MaxBudgetKopecks = p.budgetKopecks
	}
	if p.weightG > 0 {
		c.MaxWeightG = p.weightG
	}
	if p.minQtyPreserved {
		c.MinQtyPreserved = true
	}
	for _, purpose := range p.excludePurposes {
		found := false
		for _, e := range c.ExcludePurposes {
			if e == purpose {
				found = true
				break
			}
		}
		if !found {
			c.ExcludePurposes = append(c.ExcludePurposes, purpose)
		}
	}
	// Блокировка конкретных товаров по подстроке названия.
	for _, sub := range p.lockSubstrings {
		needle := strings.ToLower(strings.TrimSpace(sub))
		if needle == "" {
			continue
		}
		for _, it := range items {
			if strings.Contains(strings.ToLower(it.Name), needle) &&
				it.ProductID != "" && !containsString(c.LockedProductIDs, it.ProductID) {
				c.LockedProductIDs = append(c.LockedProductIDs, it.ProductID)
			}
		}
	}
}

func containsString(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// applyLocks блокирует позиции, чьё название содержит подстроку из цели,
// и оставляет в вариантах только оригинальный товар.
func applyLocks(lines []line, subs []string) {
	for _, sub := range subs {
		needle := strings.ToLower(strings.TrimSpace(sub))
		if needle == "" {
			continue
		}
		for i := range lines {
			if strings.Contains(strings.ToLower(lines[i].orig.Name), needle) {
				lines[i].locked = true
				lines[i].allowSubst = false
				if len(lines[i].opts) > 1 {
					lines[i].opts = lines[i].opts[:1]
				}
			}
		}
	}
}
