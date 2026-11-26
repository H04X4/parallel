package algo

import (
	"fmt"
	"sort"
	"strings"

	"github.com/H04X4/parallel/services/optimization/internal/domain"
)

// ---------------------------------------------------------------------------
// Экономия
// ---------------------------------------------------------------------------

// savingsLine — потенциальная экономия на позиции.
type savingsLine struct {
	idx    int
	saving int // копеек на всю позицию (с учётом qty)
	orig   domain.Product
	best   domain.Product
}

// strategyEconomy: два варианта — мягкая и максимальная экономия.
func strategyEconomy(lines []line, c domain.Constraints) ([]domain.Variant, []string, string) {
	orig := totalsOf(lines, selectOriginal)

	// Считаем потенциальную экономию по каждой позиции.
	var cand []savingsLine
	for i, l := range lines {
		if !l.allowSubst || len(l.opts) == 1 {
			continue
		}
		best := l.cheapest()
		qty := l.item.Qty
		if qty <= 0 {
			qty = 1
		}
		saving := lineAmount(l.orig.PriceKopecks, qty) - lineAmount(best.PriceKopecks, qty)
		if saving <= 0 {
			continue
		}
		cand = append(cand, savingsLine{idx: i, saving: saving, orig: l.orig, best: best})
	}

	// Детерминированная сортировка: экономия ↓, удельная цена ↑, название ↑, id ↑.
	sort.Slice(cand, func(a, b int) bool {
		if cand[a].saving != cand[b].saving {
			return cand[a].saving > cand[b].saving
		}
		ua, ub := cand[a].best.UnitKopecks(), cand[b].best.UnitKopecks()
		if ua != ub {
			return ua < ub
		}
		if cand[a].best.Name != cand[b].best.Name {
			return cand[a].best.Name < cand[b].best.Name
		}
		return cand[a].best.ProductID < cand[b].best.ProductID
	})

	var unfulfilled []string
	limit := maxSubstitutions(len(lines), c)

	if len(cand) == 0 {
		unfulfilled = append(unfulfilled,
			"для позиций корзины не найдено сопоставимых замен дешевле — цены уже оптимальны")
		return nil, unfulfilled, "partial"
	}
	if len(cand) > limit {
		unfulfilled = append(unfulfilled,
			fmt.Sprintf("замена ограничена %d%% позиций — экономия на остальных позициях не применялась",
				c.MaxSubstitutionPct))
	}

	// Максимальная экономия: верхняя часть списка в пределах лимита.
	maxSet := cand
	if len(maxSet) > limit {
		maxSet = maxSet[:limit]
	}
	maxVariant := buildFromSelection(lines, orig, maxSet, "economy_max", "Максимальная экономия")

	// Мягкая экономия: треть разрешённых позиций (минимум одна).
	softCount := (len(maxSet) + 2) / 3
	if softCount < 1 {
		softCount = 1
	}
	softSet := maxSet[:softCount]
	softVariant := buildFromSelection(lines, orig, softSet, "economy_soft", "Мягкая экономия")

	variants := []domain.Variant{softVariant, maxVariant}

	// Проверка пользовательских ограничений на лучшем варианте.
	if c.MaxBudgetKopecks > 0 && maxVariant.TotalKopecks > c.MaxBudgetKopecks {
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"не удалось уложиться в %d ₽: ближайший допустимый вариант — %d ₽ (не хватает %d ₽)",
			c.MaxBudgetKopecks/100, maxVariant.TotalKopecks/100,
			(maxVariant.TotalKopecks-c.MaxBudgetKopecks)/100))
		maxVariant.ConstraintsOK = false
		softVariant.ConstraintsOK = false
	}
	if c.MaxWeightG > 0 && maxVariant.WeightG > c.MaxWeightG {
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"не удалось уложиться в вес %d кг: ближайший вариант — %.1f кг",
			c.MaxWeightG/1000, float64(maxVariant.WeightG)/1000))
		maxVariant.ConstraintsOK = false
	}

	status := "ok"
	if len(unfulfilled) > 0 {
		status = "partial"
		if c.MaxBudgetKopecks > 0 && maxVariant.TotalKopecks > c.MaxBudgetKopecks &&
			maxVariant.TotalKopecks == orig.TotalKopecks {
			status = "infeasible"
		}
	}
	return variants, unfulfilled, status
}

// buildFromSelection собирает вариант из выбора "заменить эти позиции".
func buildFromSelection(lines []line, orig domain.Totals, sel []savingsLine, key, title string) domain.Variant {
	picks := make([]domain.Product, len(lines))
	for i, l := range lines {
		picks[i] = l.orig
	}
	byIdx := make(map[int]domain.Product, len(sel))
	for _, s := range sel {
		byIdx[s.idx] = s.best
	}
	for i, p := range byIdx {
		picks[i] = p
	}
	return assembleVariant(lines, picks, key, title, orig)
}

// ---------------------------------------------------------------------------
// Баланс
// ---------------------------------------------------------------------------

// strategyBalance: взвешенная многокритериальная оценка каждого варианта
// позиции: стоимость 45%, вес 30%, удельная цена 25%.
func strategyBalance(lines []line, c domain.Constraints) ([]domain.Variant, []string, string) {
	orig := totalsOf(lines, selectOriginal)
	picks := make([]domain.Product, len(lines))
	replaced := 0

	for i, l := range lines {
		if !l.allowSubst || len(l.opts) == 1 {
			picks[i] = l.orig
			continue
		}
		best, score := l.bestBalanced()
		_ = score
		picks[i] = best
		if best.ProductID != l.orig.ProductID {
			replaced++
		}
	}

	v := assembleVariant(lines, picks, "balance", "Сбалансированная корзина", orig)
	var unfulfilled []string
	if replaced == 0 {
		unfulfilled = append(unfulfilled,
			"для позиций не найдено сопоставимых замен, улучшающих баланс стоимости и веса")
	}
	if c.MaxBudgetKopecks > 0 && v.TotalKopecks > c.MaxBudgetKopecks {
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"сбалансированная корзина превышает бюджет %d ₽ на %d ₽",
			c.MaxBudgetKopecks/100, (v.TotalKopecks-c.MaxBudgetKopecks)/100))
		v.ConstraintsOK = false
	}
	status := "ok"
	if len(unfulfilled) > 0 {
		status = "partial"
	}
	return []domain.Variant{v}, unfulfilled, status
}

// bestBalanced выбирает вариант с минимальной взвешенной оценкой.
func (l line) bestBalanced() (domain.Product, float64) {
	// Нормализация внутри строки: min..max по каждому критерию.
	minP, maxP := l.opts[0].PriceKopecks, l.opts[0].PriceKopecks
	minW, maxW := l.opts[0].WeightOrVolume(), l.opts[0].WeightOrVolume()
	minU, maxU := l.opts[0].UnitKopecks(), l.opts[0].UnitKopecks()
	for _, o := range l.opts[1:] {
		p, w, u := o.PriceKopecks, o.WeightOrVolume(), o.UnitKopecks()
		if p < minP {
			minP = p
		}
		if p > maxP {
			maxP = p
		}
		if w < minW {
			minW = w
		}
		if w > maxW {
			maxW = w
		}
		if u < minU {
			minU = u
		}
		if u > maxU {
			maxU = u
		}
	}

	norm := func(v, lo, hi float64) float64 {
		if hi <= lo {
			return 0
		}
		return (v - lo) / (hi - lo)
	}

	best := l.opts[0]
	bestScore := 0.0
	first := true
	for _, o := range l.opts {
		score := 0.45*norm(float64(o.PriceKopecks), float64(minP), float64(maxP)) +
			0.30*norm(float64(o.WeightOrVolume()), float64(minW), float64(maxW)) +
			0.25*norm(o.UnitKopecks(), minU, maxU)
		if first || score < bestScore ||
			(score == bestScore && o.PriceKopecks < best.PriceKopecks) ||
			(score == bestScore && o.PriceKopecks == best.PriceKopecks &&
				strings.Compare(o.Name, best.Name) < 0) {
			best, bestScore, first = o, score, false
		}
	}
	return best, round2(bestScore)
}

// ---------------------------------------------------------------------------
// Лёгкая корзина
// ---------------------------------------------------------------------------

// strategyLight: минимизация веса при сохранении количества и назначения.
func strategyLight(lines []line, c domain.Constraints) ([]domain.Variant, []string, string) {
	orig := totalsOf(lines, selectOriginal)
	picks := make([]domain.Product, len(lines))
	for i, l := range lines {
		if !l.allowSubst {
			picks[i] = l.orig
			continue
		}
		picks[i] = l.lightest()
	}
	v := assembleVariant(lines, picks, "light", "Лёгкая корзина", orig)

	var unfulfilled []string
	if v.WeightG >= orig.WeightG {
		unfulfilled = append(unfulfilled,
			"сопоставимые замены не уменьшили вес — в каталоге нет более лёгких аналогов с сохранением назначения")
	}
	if c.MaxWeightG > 0 && v.WeightG > c.MaxWeightG {
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"вес %.1f кг превышает целевой лимит %d кг",
			float64(v.WeightG)/1000, c.MaxWeightG/1000))
		v.ConstraintsOK = false
	}
	if c.MaxBudgetKopecks > 0 && v.TotalKopecks > c.MaxBudgetKopecks {
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"лёгкая корзина дороже бюджета на %d ₽",
			(v.TotalKopecks-c.MaxBudgetKopecks)/100))
		v.ConstraintsOK = false
	}
	status := "ok"
	if len(unfulfilled) > 0 {
		status = "partial"
	}
	return []domain.Variant{v}, unfulfilled, status
}

// ---------------------------------------------------------------------------
// Разумное потребление (минимизация пищевых отходов)
// ---------------------------------------------------------------------------

// strategyZeroWaste: подбор размера упаковки так, чтобы минимизировать
// потенциальные домашние пищевые отходы (упаковка не больше нужного).
func strategyZeroWaste(lines []line, c domain.Constraints) ([]domain.Variant, []string, string) {
	orig := totalsOf(lines, selectOriginal)
	picks := make([]domain.Product, len(lines))
	reduced := 0

	for i, l := range lines {
		if !l.allowSubst {
			picks[i] = l.orig
			continue
		}
		best, wasteBefore, wasteAfter := l.bestPack()
		picks[i] = best
		if best.ProductID != l.orig.ProductID && wasteAfter < wasteBefore {
			reduced++
		}
	}

	v := assembleVariant(lines, picks, "zero_waste", "Разумное потребление", orig)
	var unfulfilled []string
	if reduced == 0 {
		unfulfilled = append(unfulfilled,
			"размеры упаковок уже соответствуют объёму покупок — снизить риск пищевых отходов не удалось")
	}
	if c.MaxBudgetKopecks > 0 && v.TotalKopecks > c.MaxBudgetKopecks {
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"вариант превышает бюджет на %d ₽",
			(v.TotalKopecks-c.MaxBudgetKopecks)/100))
		v.ConstraintsOK = false
	}
	status := "ok"
	if len(unfulfilled) > 0 {
		status = "partial"
	}
	return []domain.Variant{v}, unfulfilled, status
}

// bestPack выбирает упаковку с минимальным потенциальным остатком.
func (l line) bestPack() (domain.Product, int, int) {
	need := l.orig.WeightOrVolume()
	waste := func(p domain.Product) int {
		w := p.WeightOrVolume()
		if w <= need {
			return 0
		}
		return w - need
	}
	best := l.opts[0]
	bestWaste := waste(best)
	for _, o := range l.opts[1:] {
		w := waste(o)
		switch {
		case w < bestWaste:
			best, bestWaste = o, w
		case w == bestWaste && o.UnitKopecks() < best.UnitKopecks():
			best, bestWaste = o, w
		case w == bestWaste && o.UnitKopecks() == best.UnitKopecks() &&
			strings.Compare(o.Name, best.Name) < 0:
			best, bestWaste = o, w
		}
	}
	return best, waste(l.orig), bestWaste
}

// ---------------------------------------------------------------------------
// Любимые бренды
// ---------------------------------------------------------------------------

// strategyFavoriteBrands: экономия без замены выбранных производителей —
// замены возможны только внутри той же марки.
func strategyFavoriteBrands(lines []line, c domain.Constraints) ([]domain.Variant, []string, string) {
	orig := totalsOf(lines, selectOriginal)

	// Ограничиваем каждую строку товарами её же бренда.
	filtered := make([]line, len(lines))
	for i, l := range lines {
		nl := l
		nl.opts = nl.opts[:1]
		for _, o := range l.opts[1:] {
			if sameBrand(l.orig, o) {
				nl.opts = append(nl.opts, o)
			}
		}
		filtered[i] = nl
	}

	picks := make([]domain.Product, len(filtered))
	changed := 0
	for i, l := range filtered {
		picks[i] = l.cheapest()
		if picks[i].ProductID != l.orig.ProductID {
			changed++
		}
	}
	v := assembleVariant(filtered, picks, "favorite_brands", "Любимые бренды сохранены", orig)

	var unfulfilled []string
	if changed == 0 {
		unfulfilled = append(unfulfilled,
			"внутри выбранных брендов сопоставимых замен не найдено — бренды сохранены без изменений")
	}
	if c.MaxBudgetKopecks > 0 && v.TotalKopecks > c.MaxBudgetKopecks {
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"с сохранением брендов не удалось уложиться в %d ₽: итог %d ₽",
			c.MaxBudgetKopecks/100, v.TotalKopecks/100))
		v.ConstraintsOK = false
	}
	status := "ok"
	if len(unfulfilled) > 0 {
		status = "partial"
	}
	return []domain.Variant{v}, unfulfilled, status
}

// ---------------------------------------------------------------------------
// Социальная корзина
// ---------------------------------------------------------------------------

// strategySocial: минимизация стоимости при обязательном закрытии
// заданных категорий и жёстком бюджете.
func strategySocial(lines []line, c domain.Constraints) ([]domain.Variant, []string, string) {
	orig := totalsOf(lines, selectOriginal)
	var unfulfilled []string

	if c.MaxBudgetKopecks <= 0 {
		unfulfilled = append(unfulfilled,
			"бюджет не задан: для социальной корзины укажите максимальную сумму")
		return nil, unfulfilled, "infeasible"
	}

	required := make(map[string]struct{}, len(c.RequiredCategories))
	for _, cat := range c.RequiredCategories {
		required[cat] = struct{}{}
	}

	// Дешевейший допустимый выбор по каждой позиции.
	type entry struct {
		idx   int
		price int
		req   bool
	}
	entries := make([]entry, 0, len(lines))
	for i, l := range lines {
		_, isReq := required[l.orig.Purpose]
		entries = append(entries, entry{idx: i, price: l.cheapest().PriceKopecks, req: isReq || l.locked || c.MinQtyPreserved})
	}

	// Пока не влезли в бюджет — исключаем самые дорогие НЕобязательные позиции.
	sort.SliceStable(entries, func(a, b int) bool {
		if entries[a].req != entries[b].req {
			return entries[a].req // обязательные в конце (не исключаются)
		}
		return entries[a].price > entries[b].price
	})

	excluded := make(map[int]bool)
	total := func() int {
		sum := 0
		for _, e := range entries {
			if excluded[e.idx] {
				continue
			}
			l := lines[e.idx]
			qty := l.item.Qty
			if qty <= 0 {
				qty = 1
			}
			sum += lineAmount(l.cheapest().PriceKopecks, qty)
		}
		return sum
	}

	var dropped []string
	for total() > c.MaxBudgetKopecks {
		// Ищем самую дорогую необязательную позицию, которую ещё можно исключить.
		found := -1
		for i, e := range entries {
			if e.req || excluded[e.idx] {
				continue
			}
			found = i
			break
		}
		if found == -1 {
			break
		}
		e := entries[found]
		excluded[e.idx] = true
		dropped = append(dropped, lines[e.idx].orig.Name)
	}

	// Сборка варианта.
	picks := make([]domain.Product, 0, len(lines))
	kept := make([]line, 0, len(lines))
	for i, l := range lines {
		if excluded[i] {
			continue
		}
		picks = append(picks, l.cheapest())
		kept = append(kept, l)
	}
	if len(picks) == 0 {
		unfulfilled = append(unfulfilled,
			"бюджет не позволяет собрать даже минимальный набор обязательных категорий")
		return nil, unfulfilled, "infeasible"
	}

	v := assembleVariant(kept, picks, "social", "Социальная корзина", orig)
	// Экономия против исходной корзины (включая исключённые позиции).
	v.SavingsKopecks = orig.TotalKopecks - v.TotalKopecks
	if orig.TotalKopecks > 0 {
		v.SavingsPct = round2(float64(v.SavingsKopecks) / float64(orig.TotalKopecks) * 100)
	}

	// Покрытие обязательных категорий.
	covered := make(map[string]struct{})
	for _, l := range kept {
		if _, ok := required[l.orig.Purpose]; ok {
			covered[l.orig.Purpose] = struct{}{}
		}
	}
	var missing []string
	for cat := range required {
		if _, ok := covered[cat]; !ok {
			missing = append(missing, cat)
		}
	}
	sort.Strings(missing)

	if len(dropped) > 0 {
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"для укладки в бюджет %d ₽ исключены позиции: %s",
			c.MaxBudgetKopecks/100, strings.Join(dropped, ", ")))
	}
	if len(missing) > 0 {
		v.ConstraintsOK = false
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"не удалось закрыть обязательные категории: %s", strings.Join(missing, ", ")))
	}
	if c.MaxBudgetKopecks > 0 && v.TotalKopecks > c.MaxBudgetKopecks {
		unfulfilled = append(unfulfilled, fmt.Sprintf(
			"минимальная найденная стоимость %.2f ₽ превышает бюджет %.2f ₽",
			float64(v.TotalKopecks)/100, float64(c.MaxBudgetKopecks)/100))
		v.ConstraintsOK = false
	}

	status := "ok"
	if len(unfulfilled) > 0 {
		status = "partial"
		if len(missing) > 0 && v.TotalKopecks > c.MaxBudgetKopecks {
			status = "infeasible"
		}
	}
	v.Notes = append(v.Notes, fmt.Sprintf("закрыто категорий: %d из %d", len(covered), len(required)))
	return []domain.Variant{v}, unfulfilled, status
}
