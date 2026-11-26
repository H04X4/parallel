package algo

import (
	"fmt"
	"strings"

	"github.com/H04X4/parallel/services/optimization/internal/domain"
)

// explain формирует человекочитаемое объяснение замены с цифрами.
// Формат: «дешевле на X ₽ (Y%), тот же класс, вес 930 мл → 900 мл (−3%)».
func explain(orig, cand domain.Product, qty float64) string {
	var parts []string

	// Цена.
	switch delta := orig.PriceKopecks - cand.PriceKopecks; {
	case delta > 0:
		pct := 0.0
		if orig.PriceKopecks > 0 {
			pct = float64(delta) / float64(orig.PriceKopecks) * 100
		}
		parts = append(parts, fmt.Sprintf("дешевле на %d ₽ (%.0f%%)",
			int(float64(delta)*qty)/100, pct))
	case delta < 0:
		pct := 0.0
		if orig.PriceKopecks > 0 {
			pct = float64(-delta) / float64(orig.PriceKopecks) * 100
		}
		parts = append(parts, fmt.Sprintf("дороже на %d ₽ (%.0f%%) — компромисс по другому критерию",
			int(float64(-delta)*qty)/100, pct))
	default:
		parts = append(parts, "цена не изменилась")
	}

	// Назначение/класс.
	if orig.Purpose != "" && orig.Purpose == cand.Purpose {
		parts = append(parts, "тот же класс продуктов")
	}

	// Объём/вес.
	ow, cw := orig.WeightOrVolume(), cand.WeightOrVolume()
	if ow > 0 && cw > 0 && ow != cw {
		pct := float64(cw-ow) / float64(ow) * 100
		parts = append(parts, fmt.Sprintf("%s %s → %s (%.0f%%)",
			unitLabel(orig), formatWeight(ow), formatWeight(cw), pct))
	} else if ow > 0 && cw > 0 {
		parts = append(parts, fmt.Sprintf("объём сохранён (%s)", formatWeight(ow)))
	}

	// Удельная цена — ключевой показатель «выгодности».
	if ou, cu := orig.UnitKopecks(), cand.UnitKopecks(); ou > 0 && cu > 0 && ou != cu {
		pct := (cu - ou) / ou * 100
		if pct < 0 {
			parts = append(parts, fmt.Sprintf("удельная цена %.0f%%", pct))
		}
	}

	// Бренд.
	switch {
	case orig.Brand != "" && cand.Brand != "":
		if strings.EqualFold(orig.Brand, cand.Brand) {
			parts = append(parts, "тот же бренд")
		} else {
			parts = append(parts, fmt.Sprintf("бренд %s → %s", orig.Brand, cand.Brand))
		}
	case cand.Brand != "":
		parts = append(parts, "бренд "+cand.Brand)
	}

	return strings.Join(parts, ", ")
}

// unitLabel — единица измерения исходного товара.
func unitLabel(p domain.Product) string {
	if p.VolumeML > 0 && p.WeightG == 0 {
		return "объём"
	}
	return "вес"
}

// formatWeight форматирует граммы/миллитры.
func formatWeight(v int) string {
	if v >= 1000 {
		return fmt.Sprintf("%.2f кг", float64(v)/1000)
	}
	return fmt.Sprintf("%d г", v)
}
