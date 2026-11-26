// Package algo — детерминированный алгоритм многокритериальной оптимизации
// продуктовой корзины.
//
// Принципы:
//   - детерминизм: одинаковый вход всегда даёт одинаковый выход
//     (все выборы имеют явные лексикографические tie-break'и);
//   - ограничения пользователя — жёсткие: позиции с locked=true и товары
//     из keep_brands/exclude_purposes не заменяются никогда;
//   - количество и назначение продуктов сохраняется: корзину нельзя
//     "дешевить" удалением необходимых позиций;
//   - каждая замена сопровождается объяснением с цифрами;
//   - если ограничения невыполнимы — честный статус и список unfulfilled
//     с ближайшим допустимым вариантом.
package algo

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/H04X4/parallel/services/optimization/internal/domain"
)

// line — одна позиция корзины вместе с допустимыми вариантами замены.
type line struct {
	item       domain.BasketItem
	orig       domain.Product
	opts       []domain.Product // opts[0] всегда orig
	locked     bool
	allowSubst bool
}

// Solve — точка входа алгоритма.
//
// items — позиции исходной корзины;
// candidates — кандидаты на замену по product_id (без оригинала);
// req — режим, цель и ограничения.
func Solve(items []domain.BasketItem, candidates map[string][]domain.Product, req domain.Request) (domain.Run, error) {
	if len(items) == 0 {
		return domain.Run{}, domain.ErrEmptyBasket
	}
	if !domain.ValidMode(req.Mode) {
		return domain.Run{}, fmt.Errorf("%w: неизвестный режим %q", domain.ErrInvalidInput, req.Mode)
	}
	req.Constraints.Normalize()

	// Цель «своя реальность» преобразуется в проверяемые ограничения
	// ДО построения позиций — иначе локи и исключения не подействуют.
	var goalParsed parsedGoal
	if req.Mode == domain.ModeCustom {
		goalParsed = parseGoal(strings.TrimSpace(req.Goal))
		applyParsed(&req.Constraints, goalParsed, items)
	}

	lines := buildLines(items, candidates, req.Constraints)
	if len(lines) == 0 {
		return domain.Run{}, domain.ErrEmptyBasket
	}
	// Страховка: блокировки по названию применяются и к построенным позициям.
	if len(goalParsed.lockSubstrings) > 0 {
		applyLocks(lines, goalParsed.lockSubstrings)
	}

	run := domain.Run{
		Mode:        req.Mode,
		Goal:        strings.TrimSpace(req.Goal),
		Constraints: req.Constraints,
		Original:    totalsOf(lines, selectOriginal),
		Status:      "ok",
	}
	run.Unfulfilled = append(run.Unfulfilled, goalParsed.notes...)

	limits := req.Constraints
	recipients := req.Constraints.RecipientCount
	if req.Mode == domain.ModeSocial && recipients > 0 {
		limits.MaxBudgetKopecks /= recipients
	}
	variants, unfulfilled, status := dispatch(req.Mode, lines, limits, run.Goal)
	run.Variants = append([]domain.Variant{originalVariant(lines, run.Original)}, variants...)
	run.Unfulfilled = append(run.Unfulfilled, unfulfilled...)
	run.Tradeoffs = buildTradeoffs(run.Original, variants)

	// Дополнительный контроль: ни один вариант не должен нарушать
	// жёсткие ограничения (защита от ошибок стратегий).
	for i := range run.Variants {
		enforceHard(&run.Variants[i], limits)
	}

	if req.Mode == domain.ModeSocial && recipients > 0 {
		for i := range run.Variants {
			variant := &run.Variants[i]
			if limits.MaxBudgetKopecks == 0 {
				variant.ConstraintsOK = false
			}
			if !variant.ConstraintsOK || variant.Key == "original" {
				continue
			}
			cost := variant.TotalKopecks * recipients
			variant.Coverage = &domain.Coverage{Requested: recipients, Sets: recipients,
				CostKopecks: cost, RemainingKopecks: req.Constraints.MaxBudgetKopecks - cost}
		}
	}

	if len(run.Variants) > 1 && !run.Variants[0].ConstraintsOK {
		found := false
		for _, variant := range run.Variants[1:] {
			found = found || variant.ConstraintsOK
		}
		if !found && len(run.Unfulfilled) == 0 {
			run.Unfulfilled = append(run.Unfulfilled, "ни один найденный вариант не выполняет все ограничения")
		}
	}

	// Проверка целевого процента экономии из пользовательской формулировки.
	if goalParsed.targetSavingsPct > 0 && len(variants) > 0 {
		best := bestSavingsPct(variants)
		if best < float64(goalParsed.targetSavingsPct) {
			run.Unfulfilled = append(run.Unfulfilled, fmt.Sprintf(
				"цель «дешевле на %d%%» не достигнута: реально удалось снизить стоимость на %.1f%% — "+
					"ближайший допустимый вариант уже построен",
				goalParsed.targetSavingsPct, best))
		}
	}

	// Статус обобщает все замечания.
	run.Status = status
	if run.Status == "ok" && len(run.Unfulfilled) > 0 {
		run.Status = "partial"
	}
	return run, nil
}

// bestSavingsPct — максимальный достигнутый процент экономии среди вариантов.
func bestSavingsPct(variants []domain.Variant) float64 {
	best := 0.0
	for _, v := range variants {
		if v.SavingsPct > best {
			best = v.SavingsPct
		}
	}
	return best
}

// dispatch выбирает стратегию по режиму.
func dispatch(mode string, lines []line, c domain.Constraints, goal string) ([]domain.Variant, []string, string) {
	switch mode {
	case domain.ModeEconomy:
		return strategyEconomy(lines, c)
	case domain.ModeBalance:
		return strategyBalance(lines, c)
	case domain.ModeLight:
		return strategyLight(lines, c)
	case domain.ModeZeroWaste:
		return strategyZeroWaste(lines, c)
	case domain.ModeFavoriteBrands:
		return strategyFavoriteBrands(lines, c)
	case domain.ModeSocial:
		return strategySocial(lines, c)
	case domain.ModeCustom:
		return strategyEconomy(lines, c)
	default:
		return strategyEconomy(lines, c)
	}
}

// buildLines собирает допустимые варианты для каждой позиции.
func buildLines(items []domain.BasketItem, candidates map[string][]domain.Product, c domain.Constraints) []line {
	lockedIDs := make(map[string]struct{}, len(c.LockedProductIDs))
	for _, id := range c.LockedProductIDs {
		lockedIDs[id] = struct{}{}
	}
	excluded := make(map[string]struct{}, len(c.ExcludePurposes))
	for _, p := range c.ExcludePurposes {
		excluded[p] = struct{}{}
	}
	keepBrands := make(map[string]struct{}, len(c.KeepBrands))
	for _, b := range c.KeepBrands {
		keepBrands[strings.ToLower(strings.TrimSpace(b))] = struct{}{}
	}

	lines := make([]line, 0, len(items))
	for _, it := range items {
		l := line{item: it}

		// Оригинал: из каталога или синтез из данных корзины.
		orig := domain.Product{
			ProductID:    it.ProductID,
			Name:         it.Name,
			Brand:        it.Brand,
			Purpose:      "other",
			PriceKopecks: 0,
		}
		if it.UnitPriceKopecks != nil {
			orig.PriceKopecks = *it.UnitPriceKopecks
		}
		if it.WeightG != nil {
			orig.WeightG = *it.WeightG
		}

		// Оригинал из кандидатов (если каталог вернул его с полными данными).
		for _, cand := range candidates[it.ProductID] {
			if cand.ProductID == it.ProductID {
				orig = cand
				if it.UnitPriceKopecks != nil {
					orig.PriceKopecks = *it.UnitPriceKopecks
				}
				break
			}
		}
		l.orig = orig

		// Замена возможна только при известном товаре каталога.
		if it.ProductID == "" {
			l.locked = true
			l.allowSubst = false
			l.opts = []domain.Product{orig}
			lines = append(lines, l)
			continue
		}

		_, isLocked := lockedIDs[it.ProductID]
		l.locked = it.Locked || isLocked

		_, purposeExcluded := excluded[orig.Purpose]
		_, brandMustKeep := keepBrands[strings.ToLower(strings.TrimSpace(orig.Brand))]

		l.allowSubst = !l.locked && !purposeExcluded

		opts := []domain.Product{orig}
		if l.allowSubst {
			for _, cand := range candidates[it.ProductID] {
				if cand.ProductID == orig.ProductID {
					continue
				}
				if !comparable(orig, cand) {
					continue
				}
				if brandMustKeep && !sameBrand(orig, cand) {
					continue
				}
				opts = append(opts, cand)
			}
		}
		l.opts = opts
		lines = append(lines, l)
	}
	return lines
}

// comparable проверяет, что кандидат сохраняет назначение и объём продукта.
func comparable(orig, cand domain.Product) bool {
	if cand.PriceKopecks <= 0 {
		return false
	}
	// Назначение обязано совпадать — это главное правило замены.
	if orig.Purpose != cand.Purpose ||
		((orig.Purpose == "" || orig.Purpose == "other") && (orig.CategoryID == "" || orig.CategoryID != cand.CategoryID)) {
		return false
	}
	// Объём/вес: отклонение не более 30% (иначе это другая порция).
	ow, cw := orig.WeightOrVolume(), cand.WeightOrVolume()
	if ow > 0 && cw > 0 {
		diff := float64(cw-ow) / float64(ow)
		if diff < -0.30 || diff > 0.30 {
			return false
		}
	}
	// Удельная цена не должна быть катастрофически выше (не хуже сделки >50%).
	if ou, cu := orig.UnitKopecks(), cand.UnitKopecks(); ou > 0 && cu > ou*1.5 {
		return false
	}
	return true
}

func sameBrand(a, b domain.Product) bool {
	return strings.EqualFold(strings.TrimSpace(a.Brand), strings.TrimSpace(b.Brand))
}

// selectOriginal — стратегия «оставить как есть».
func selectOriginal(l line) domain.Product { return l.orig }

// pickTotal считает итог для стратегии выбора.
func totalsOf(lines []line, pick func(line) domain.Product) domain.Totals {
	var t domain.Totals
	for _, l := range lines {
		p := pick(l)
		qty := l.item.Qty
		if qty <= 0 {
			qty = 1
		}
		t.TotalKopecks += lineAmount(p.PriceKopecks, qty)
		t.WeightG += lineAmount(p.WeightOrVolume(), qty)
		t.ItemsCount += qty
		t.PositionsCount++
	}
	return t
}

// originalVariant собирает вариант «Исходная корзина».
func originalVariant(lines []line, totals domain.Totals) domain.Variant {
	v := domain.Variant{
		Key:            "original",
		Title:          "Исходная корзина",
		TotalKopecks:   totals.TotalKopecks,
		SavingsKopecks: 0,
		SavingsPct:     0,
		WeightG:        totals.WeightG,
		ItemsCount:     totals.ItemsCount,
		PositionsCount: totals.PositionsCount,
		ConstraintsOK:  true,
	}
	for _, l := range lines {
		qty := l.item.Qty
		if qty <= 0 {
			qty = 1
		}
		price := l.orig.PriceKopecks
		w := l.orig.WeightOrVolume()
		v.Items = append(v.Items, domain.VariantItem{
			BasketItemID:     l.item.ID,
			ProductID:        l.orig.ProductID,
			Name:             l.orig.Name,
			Brand:            l.orig.Brand,
			Qty:              qty,
			UnitPriceKopecks: intPtr(price),
			WeightG:          w,
			Locked:           l.locked,
		})
	}
	return v
}

func intPtr(v int) *int { return &v }

// assembleVariant собирает вариант из выбранного построчно решения.
func assembleVariant(lines []line, picks []domain.Product, key, title string, origTotals domain.Totals) domain.Variant {
	v := domain.Variant{
		Key:           key,
		Title:         title,
		Items:         make([]domain.VariantItem, 0, len(lines)),
		Notes:         nil,
		ConstraintsOK: true,
	}
	for i, l := range lines {
		p := picks[i]
		qty := l.item.Qty
		if qty <= 0 {
			qty = 1
		}
		w := p.WeightOrVolume()
		v.TotalKopecks += lineAmount(p.PriceKopecks, qty)
		v.WeightG += lineAmount(w, qty)
		v.ItemsCount += qty
		v.PositionsCount++

		item := domain.VariantItem{
			BasketItemID:     l.item.ID,
			ProductID:        p.ProductID,
			Name:             p.Name,
			Brand:            p.Brand,
			Qty:              qty,
			UnitPriceKopecks: intPtr(p.PriceKopecks),
			WeightG:          w,
			Locked:           l.locked,
		}

		if p.ProductID != l.orig.ProductID {
			item.ReplacedFrom = &l.orig
			item.Reason = explain(l.orig, p, qty)
			v.ReplacementsCount++
			v.Replacements = append(v.Replacements, domain.Replacement{
				BasketItemID:   l.item.ID,
				FromProductID:  l.orig.ProductID,
				ToProductID:    p.ProductID,
				FromName:       l.orig.Name,
				ToName:         p.Name,
				SavingsKopecks: lineAmount(l.orig.PriceKopecks, qty) - lineAmount(p.PriceKopecks, qty),
				WeightDeltaG:   lineAmount(p.WeightOrVolume(), qty) - lineAmount(l.orig.WeightOrVolume(), qty),
				Reason:         item.Reason,
			})
		}
		v.Items = append(v.Items, item)
	}

	v.SavingsKopecks = origTotals.TotalKopecks - v.TotalKopecks
	if origTotals.TotalKopecks > 0 {
		v.SavingsPct = round2(float64(v.SavingsKopecks) / float64(origTotals.TotalKopecks) * 100)
	}
	v.ReplacementsCount = len(v.Replacements)
	return v
}

func lineAmount(value int, qty float64) int {
	return int(math.Round(float64(value) * qty))
}

func round2(f float64) float64 {
	return math.Round(f*100) / 100
}

// maxSubstitutions — сколько позиций в максимуме допустимо заменить.
func maxSubstitutions(n int, c domain.Constraints) int {
	if c.MaxSubstitutionPct >= 100 {
		return n
	}
	m := n * c.MaxSubstitutionPct / 100
	if m < 1 && c.MaxSubstitutionPct > 0 && n > 0 {
		m = 1
	}
	return m
}

// cheapest возвращает самый дешёвый вариант (с tie-break'ом).
func (l line) cheapest() domain.Product {
	best := l.opts[0]
	for _, o := range l.opts[1:] {
		if o.PriceKopecks < best.PriceKopecks ||
			(o.PriceKopecks == best.PriceKopecks && o.UnitKopecks() < best.UnitKopecks()) ||
			(o.PriceKopecks == best.PriceKopecks && o.UnitKopecks() == best.UnitKopecks() &&
				strings.Compare(o.Name, best.Name) < 0) {
			best = o
		}
	}
	return best
}

// lightest возвращает самый лёгкий вариант.
func (l line) lightest() domain.Product {
	best := l.opts[0]
	for _, o := range l.opts[1:] {
		ow, bw := o.WeightOrVolume(), best.WeightOrVolume()
		if ow == 0 {
			continue
		}
		if bw == 0 || ow < bw || (ow == bw && o.PriceKopecks < best.PriceKopecks) ||
			(ow == bw && o.PriceKopecks == best.PriceKopecks && strings.Compare(o.Name, best.Name) < 0) {
			best = o
		}
	}
	return best
}

// buildTradeoffs описывает компромиссы между исходной корзиной и вариантами.
func buildTradeoffs(orig domain.Totals, variants []domain.Variant) []domain.Tradeoff {
	var out []domain.Tradeoff
	for _, v := range variants {
		if v.Key == "original" {
			continue
		}
		if d := orig.WeightG - v.WeightG; d != 0 {
			out = append(out, domain.Tradeoff{
				Axis:  "weight",
				Delta: d,
				Note:  fmt.Sprintf("%s: %s на %d г", v.Title, deltaWord(d), abs(d)),
			})
		}
		if d := v.SavingsKopecks; d != 0 {
			out = append(out, domain.Tradeoff{
				Axis:  "cost",
				Delta: d,
				Note:  fmt.Sprintf("%s: экономия %d ₽ (%.1f%%)", v.Title, d/100, v.SavingsPct),
			})
		}
	}
	return out
}

func deltaWord(d int) string {
	if d > 0 {
		return "легче"
	}
	return "тяжелее"
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// enforceHard — страховка: жёсткие ограничения не могут быть нарушены
// даже при ошибке стратегии.
func enforceHard(v *domain.Variant, c domain.Constraints) {
	if c.MaxBudgetKopecks > 0 && v.TotalKopecks > c.MaxBudgetKopecks {
		v.ConstraintsOK = false
	}
	if c.MaxWeightG > 0 && v.WeightG > c.MaxWeightG {
		v.ConstraintsOK = false
	}
}

// sortedKeys — детерминированный порядок обхода карты кандидатов.
func sortedKeys(m map[string][]domain.Product) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
