package algo

import (
	"fmt"
	"testing"

	"github.com/H04X4/parallel/services/optimization/internal/domain"
)

// --- фикстуры ---------------------------------------------------------------

func ptr(v int) *int { return &v }

// demoCatalog — простой каталог для тестов.
func demoCatalog() map[string][]domain.Product {
	return map[string][]domain.Product{
		"p-milk": {
			{ProductID: "p-milk", Name: "Молоко 3.2% 930 мл", Brand: "Домик в деревне", Purpose: "milk", CategoryID: "milk", PriceKopecks: 8990, WeightG: 930, VolumeML: 930},
			{ProductID: "p-milk2", Name: "Молоко 3.2% 900 мл", Brand: "Молочные реки", Purpose: "milk", CategoryID: "milk", PriceKopecks: 7490, WeightG: 900, VolumeML: 900},
			{ProductID: "p-milk3", Name: "Молоко 2.5% 930 мл", Brand: "Простоквашино", Purpose: "milk", CategoryID: "milk", PriceKopecks: 9490, WeightG: 930, VolumeML: 930},
			// Не сопоставимо: другой назначение.
			{ProductID: "p-milk-big", Name: "Молоко 3.2% 2 л", Brand: "Домик в деревне", Purpose: "milk", CategoryID: "milk", PriceKopecks: 15990, WeightG: 2000, VolumeML: 2000},
		},
		"p-bread": {
			{ProductID: "p-bread", Name: "Хлеб бородинский 400 г", Brand: "Хлебный дом", Purpose: "bread", CategoryID: "bread", PriceKopecks: 4590, WeightG: 400},
			{ProductID: "p-bread2", Name: "Хлеб бородинский 450 г", Brand: "Каравай", Purpose: "bread", CategoryID: "bread", PriceKopecks: 4190, WeightG: 450},
		},
		"p-coffee": {
			{ProductID: "p-coffee", Name: "Кофе молотый 250 г", Brand: "Jardin", Purpose: "coffee", CategoryID: "coffee", PriceKopecks: 39900, WeightG: 250},
			{ProductID: "p-coffee2", Name: "Кофе молотый 250 г", Brand: "Nescafe", Purpose: "coffee", CategoryID: "coffee", PriceKopecks: 32900, WeightG: 250},
		},
	}
}

func item(id, productID, name, brand string, qty float64, price, weight int, locked bool) domain.BasketItem {
	return domain.BasketItem{
		ID: id, ProductID: productID, Name: name, Brand: brand, Qty: qty,
		UnitPriceKopecks: ptr(price), WeightG: ptr(weight), Locked: locked,
	}
}

func demoBasket() []domain.BasketItem {
	return []domain.BasketItem{
		item("i1", "p-milk", "Молоко 3.2% 930 мл", "Домик в деревне", 1, 8990, 930, false),
		item("i2", "p-bread", "Хлеб бородинский 400 г", "Хлебный дом", 1, 4590, 400, false),
		item("i3", "p-coffee", "Кофе молотый 250 г", "Jardin", 1, 39900, 250, false),
	}
}

// --- тесты ------------------------------------------------------------------

// Экономия должна реально снижать стоимость и не превышать исходную корзину.
func TestEconomySavesMoney(t *testing.T) {
	run, err := Solve(demoBasket(), demoCatalog(), domain.Request{
		BasketID: "b1", Mode: domain.ModeEconomy,
	})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if run.Status != "ok" && run.Status != "partial" {
		t.Fatalf("неожиданный статус: %s", run.Status)
	}
	if len(run.Variants) < 2 {
		t.Fatalf("ожидалось минимум 2 варианта, получено %d", len(run.Variants))
	}
	if run.Variants[0].Key != "original" {
		t.Fatalf("первый вариант всегда исходный, получено %q", run.Variants[0].Key)
	}
	// Итог по позициям обязан сходиться: original == исходная корзина.
	if run.Original.TotalKopecks != 8990+4590+39900 {
		t.Fatalf("неверный итог исходной корзины: %d", run.Original.TotalKopecks)
	}
	last := run.Variants[len(run.Variants)-1]
	if last.TotalKopecks >= run.Original.TotalKopecks {
		t.Fatalf("максимальная экономия не снизила стоимость: %d >= %d",
			last.TotalKopecks, run.Original.TotalKopecks)
	}
	// Экономия на молоке (8990→7490) и хлебе (4590→4190), кофе тоже дешевле.
	wantMax := 7490 + 4190 + 32900
	if last.TotalKopecks != wantMax {
		t.Fatalf("максимальная экономия: ожидалось %d, получено %d", wantMax, last.TotalKopecks)
	}
}

// Заблокированная позиция никогда не заменяется.
func TestLockedItemsNeverReplaced(t *testing.T) {
	items := demoBasket()
	items[0].Locked = true // молоко заблокировано

	run, err := Solve(items, demoCatalog(), domain.Request{BasketID: "b1", Mode: domain.ModeEconomy})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	for _, v := range run.Variants {
		for _, it := range v.Items {
			if it.BasketItemID == "i1" && it.ProductID != "p-milk" {
				t.Fatalf("заблокированная позиция заменена в варианте %q: %s", v.Key, it.ProductID)
			}
		}
	}
}

// Ограничение max_substitution_pct ограничивает число замен.
func TestMaxSubstitutionPct(t *testing.T) {
	run, err := Solve(demoBasket(), demoCatalog(), domain.Request{
		BasketID: "b1", Mode: domain.ModeEconomy,
		Constraints: domain.Constraints{MaxSubstitutionPct: 33},
	})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	last := run.Variants[len(run.Variants)-1]
	if last.ReplacementsCount > 1 {
		t.Fatalf("при лимите 33%% от 3 позиций допустима 1 замена, получено %d", last.ReplacementsCount)
	}
}

// keep_brands не позволяет менять бренд.
func TestKeepBrands(t *testing.T) {
	run, err := Solve(demoBasket(), demoCatalog(), domain.Request{
		BasketID: "b1", Mode: domain.ModeEconomy,
		Constraints: domain.Constraints{KeepBrands: []string{"Домик в деревне"}},
	})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	for _, v := range run.Variants {
		for _, it := range v.Items {
			if it.BasketItemID == "i1" && it.Brand != "Домик в деревне" {
				t.Fatalf("бренд нарушен в варианте %q: %s", v.Key, it.Brand)
			}
		}
	}
}

// Каждая замена имеет текстовое объяснение.
func TestEveryReplacementExplained(t *testing.T) {
	run, err := Solve(demoBasket(), demoCatalog(), domain.Request{BasketID: "b1", Mode: domain.ModeEconomy})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	found := 0
	for _, v := range run.Variants {
		for _, r := range v.Replacements {
			found++
			if len(r.Reason) < 10 {
				t.Fatalf("замена без объяснения: %+v", r)
			}
		}
	}
	if found == 0 {
		t.Fatal("не найдено ни одной замены — экономия не работает")
	}
}

// Количество позиций и товаров сохраняется (нельзя «дешевить» удалением).
func TestQuantitiesPreserved(t *testing.T) {
	for _, mode := range []string{"economy", "balance", "light", "zero_waste", "favorite_brands"} {
		items := demoBasket()
		items[0].Qty = 2
		run, err := Solve(items, demoCatalog(), domain.Request{BasketID: "b1", Mode: mode})
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		for _, v := range run.Variants {
			if v.PositionsCount != len(items) {
				t.Fatalf("%s/%s: потеряны позиции: %d != %d", mode, v.Key, v.PositionsCount, len(items))
			}
			if v.ItemsCount != 4 { // 2*молоко + хлеб + кофе
				t.Fatalf("%s/%s: изменилось количество товаров: %g != 4", mode, v.Key, v.ItemsCount)
			}
		}
	}
}

// Детерминизм: два запуска дают идентичный результат.
func TestDeterministic(t *testing.T) {
	req := domain.Request{BasketID: "b1", Mode: domain.ModeEconomy,
		Constraints: domain.Constraints{MaxSubstitutionPct: 60}}
	a, err := Solve(demoBasket(), demoCatalog(), req)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	b, err := Solve(demoBasket(), demoCatalog(), req)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if len(a.Variants) != len(b.Variants) {
		t.Fatalf("разное число вариантов: %d != %d", len(a.Variants), len(b.Variants))
	}
	for i := range a.Variants {
		if a.Variants[i].TotalKopecks != b.Variants[i].TotalKopecks {
			t.Fatalf("недетерминированная экономия в %q: %d != %d",
				a.Variants[i].Key, a.Variants[i].TotalKopecks, b.Variants[i].TotalKopecks)
		}
		if len(a.Variants[i].Replacements) != len(b.Variants[i].Replacements) {
			t.Fatalf("недетерминированные замены в %q", a.Variants[i].Key)
		}
	}
}

// Невыполнимый бюджет даёт честный статус и пояснение.
func TestInfeasibleBudget(t *testing.T) {
	run, err := Solve(demoBasket(), demoCatalog(), domain.Request{
		BasketID: "b1", Mode: domain.ModeEconomy,
		Constraints: domain.Constraints{MaxBudgetKopecks: 1000}, // 10 ₽
	})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if run.Status == "ok" {
		t.Fatalf("бюджет 10 ₽ невыполним, статус не может быть ok")
	}
	if len(run.Unfulfilled) == 0 {
		t.Fatal("должен быть честный список unfulfilled")
	}
	best := run.Variants[len(run.Variants)-1]
	if best.TotalKopecks <= 1000 {
		t.Fatalf("итог %d противоречит ожидаемому превышению", best.TotalKopecks)
	}
}

// Лёгкая корзина не утяжеляет и не дорожает без причины.
func TestLightModeReducesWeight(t *testing.T) {
	cats := map[string][]domain.Product{
		"p-milk": {
			{ProductID: "p-milk", Name: "Молоко 3.2% 930 мл", Brand: "A", Purpose: "milk", PriceKopecks: 8990, WeightG: 930},
			{ProductID: "p-milk-light", Name: "Молоко 3.2% 850 мл", Brand: "B", Purpose: "milk", PriceKopecks: 8490, WeightG: 850},
		},
	}
	items := []domain.BasketItem{item("i1", "p-milk", "Молоко 3.2% 930 мл", "A", 1, 8990, 930, false)}
	run, err := Solve(items, cats, domain.Request{BasketID: "b1", Mode: domain.ModeLight})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	v := run.Variants[1]
	if v.WeightG >= 930 {
		t.Fatalf("вес не уменьшился: %d", v.WeightG)
	}
}

// Социальная корзина: укладка в бюджет за счёт необязательных позиций.
func TestSocialBudget(t *testing.T) {
	items := []domain.BasketItem{
		item("i1", "p-milk", "Молоко", "", 1, 8990, 930, false),
		item("i2", "p-bread", "Хлеб", "", 1, 4590, 400, false),
		item("i3", "p-coffee", "Кофе", "", 1, 39900, 250, false),
	}
	run, err := Solve(items, demoCatalog(), domain.Request{
		BasketID: "b1", Mode: domain.ModeSocial,
		Constraints: domain.Constraints{
			MaxBudgetKopecks:   15000, // 150 ₽
			RequiredCategories: []string{"milk", "bread"},
		},
	})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	social := run.Variants[len(run.Variants)-1]
	if social.TotalKopecks > 15000 {
		t.Fatalf("социальная корзина %d превышает бюджет 15000", social.TotalKopecks)
	}
	// Обязательные категории сохранены.
	hasMilk, hasBread := false, false
	for _, it := range social.Items {
		if it.ProductID == "p-milk" || it.ProductID == "p-milk2" || it.ProductID == "p-milk3" {
			hasMilk = true
		}
		if it.ProductID == "p-bread" || it.ProductID == "p-bread2" {
			hasBread = true
		}
	}
	if !hasMilk || !hasBread {
		t.Fatalf("обязательные категории потеряны: milk=%v bread=%v", hasMilk, hasBread)
	}
}

// Разумное потребление: упаковка не больше нужного объёма.
func TestZeroWastePackSize(t *testing.T) {
	cats := map[string][]domain.Product{
		"p-grain": {
			{ProductID: "p-grain", Name: "Гречка 900 г", Brand: "A", Purpose: "grain", PriceKopecks: 9990, WeightG: 900},
			{ProductID: "p-grain-small", Name: "Гречка 450 г", Brand: "B", Purpose: "grain", PriceKopecks: 5490, WeightG: 450},
			{ProductID: "p-grain-big", Name: "Гречка 1300 г", Brand: "C", Purpose: "grain", PriceKopecks: 13990, WeightG: 1300},
		},
	}
	items := []domain.BasketItem{item("i1", "p-grain", "Гречка 900 г", "A", 1, 9990, 900, false)}
	run, err := Solve(items, cats, domain.Request{BasketID: "b1", Mode: domain.ModeZeroWaste})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	v := run.Variants[len(run.Variants)-1]
	for _, it := range v.Items {
		if it.ProductID == "p-grain-big" {
			t.Fatal("упаковка больше нужного объёма увеличивает риск отходов")
		}
	}
}

// «Своя реальность»: бюджет распознаётся из текста.
func TestCustomGoalBudget(t *testing.T) {
	run, err := Solve(demoBasket(), demoCatalog(), domain.Request{
		BasketID: "b1", Mode: domain.ModeCustom, Goal: "уложись в 1500 рублей",
	})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if run.Constraints.MaxBudgetKopecks != 150000 {
		t.Fatalf("бюджет не распознан: %d", run.Constraints.MaxBudgetKopecks)
	}
}

// «Своя реальность»: запрет на замену по названию распознаётся.
func TestCustomGoalLockByName(t *testing.T) {
	run, err := Solve(demoBasket(), demoCatalog(), domain.Request{
		BasketID: "b1", Mode: domain.ModeCustom, Goal: "сделай дешевле на 20%, но не меняй кофе",
	})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	for _, v := range run.Variants {
		for _, it := range v.Items {
			if it.BasketItemID == "i3" && it.ProductID != "p-coffee" {
				t.Fatalf("кофе заменён вопреки цели в варианте %q", v.Key)
			}
		}
	}
	if len(run.Constraints.LockedProductIDs) == 0 && len(run.Constraints.ExcludePurposes) == 0 {
		t.Fatal("позиция «кофе» должна быть заблокирована (локом или исключением назначения)")
	}
}

// Неверный режим отклоняется.
func TestInvalidMode(t *testing.T) {
	if _, err := Solve(demoBasket(), demoCatalog(), domain.Request{Mode: "nope"}); err == nil {
		t.Fatal("ожидалась ошибка на неизвестном режиме")
	}
}

// Пустая корзина отклоняется.
func TestEmptyBasket(t *testing.T) {
	if _, err := Solve(nil, nil, domain.Request{Mode: domain.ModeEconomy}); err == nil {
		t.Fatal("ожидалась ошибка на пустой корзине")
	}
}

// Сопоставимость: другой назначение и огромный объём отсекаются.
func TestComparabilityRules(t *testing.T) {
	orig := domain.Product{ProductID: "x", Name: "A", Purpose: "milk", PriceKopecks: 10000, WeightG: 900}
	cases := []struct {
		name string
		p    domain.Product
		want bool
	}{
		{"другой назначение", domain.Product{Purpose: "meat", PriceKopecks: 9000, WeightG: 900}, false},
		{"объём в 2 раза больше", domain.Product{Purpose: "milk", PriceKopecks: 9000, WeightG: 2000}, false},
		{"объём +20%", domain.Product{Purpose: "milk", PriceKopecks: 9000, WeightG: 1080}, true},
		{"удельная цена вдвое", domain.Product{Purpose: "milk", PriceKopecks: 30000, WeightG: 1350}, false},
		{"цена 0", domain.Product{Purpose: "milk", PriceKopecks: 0, WeightG: 900}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := comparable(orig, tc.p); got != tc.want {
				t.Fatalf("comparable = %v, ожидалось %v", got, tc.want)
			}
		})
	}
}

// --- бенчмарки --------------------------------------------------------------

func BenchmarkEconomy(b *testing.B) {
	cats := demoCatalog()
	items := demoBasket()
	// Раздуваем корзину до 50 позиций.
	for i := 0; i < 16; i++ {
		items = append(items, item(fmt.Sprintf("m%d", i), "p-milk",
			fmt.Sprintf("Молоко %d", i), "", 1, 8990, 930, false))
		items = append(items, item(fmt.Sprintf("br%d", i), "p-bread",
			fmt.Sprintf("Хлеб %d", i), "", 1, 4590, 400, false))
	}
	req := domain.Request{BasketID: "b", Mode: domain.ModeEconomy}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Solve(items, cats, req); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBalance(b *testing.B) {
	cats := demoCatalog()
	items := demoBasket()
	req := domain.Request{BasketID: "b", Mode: domain.ModeBalance}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Solve(items, cats, req); err != nil {
			b.Fatal(err)
		}
	}
}

func TestSocialReportsCoverageOnlyWhenBudgetFits(t *testing.T) {
	items := []domain.BasketItem{item("i1", "p-milk", "Молоко", "", 2, 8990, 930, true)}
	for _, budget := range []int{60000, 50000} {
		run, err := Solve(items, demoCatalog(), domain.Request{
			Mode:        domain.ModeSocial,
			Constraints: domain.Constraints{MaxBudgetKopecks: budget, RecipientCount: 3, MinQtyPreserved: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		variant := run.Variants[1]
		wantCoverage := budget == 60000
		if variant.ConstraintsOK != wantCoverage || (variant.Coverage != nil) != wantCoverage || len(variant.Items) != 1 {
			t.Fatalf("budget %d: %+v", budget, variant)
		}
		if wantCoverage && (variant.Coverage.Sets != 3 || variant.Coverage.CostKopecks != 53940 || variant.Coverage.RemainingKopecks != 6060) {
			t.Fatalf("incorrect coverage: %+v", variant.Coverage)
		}
	}
}
