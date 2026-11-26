// Package postgres: демонстрационный каталог.
//
// Внешний API Пятёрочки (5ka.ru) отвечает 403 на прямые HTTP-запросы, а
// правила конкурса запрещают обходить антибот-защиту. Поэтому сервис
// работает с явно помеченным демонстрационным каталогом (source='demo'),
// который никогда не выдаётся за реальные данные сети.
//
// Seed детерминирован, идемпотентен и выполняется при первом старте.
package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/H04X4/parallel/services/catalog/internal/domain"
	"github.com/H04X4/parallel/services/catalog/internal/infrastructure/postgres/sqlc"
)

// SeedIfEmpty наполняет каталог демонстрационными данными, если он пуст.
func SeedIfEmpty(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger) error {
	q := sqlc.New(pool)
	n, err := q.CountStores(ctx)
	if err != nil {
		return fmt.Errorf("проверка каталога: %w", err)
	}
	if n > 0 {
		first, err := toUUID(demoStores[0].ID)
		if err != nil {
			return err
		}
		if prod, err := q.CountProductsByStore(ctx, first); err == nil && prod > 0 {
			return nil // уже наполнено
		}
	}

	totalStores, totalProducts := 0, 0
	for _, st := range demoStores {
		sid, err := uuid.Parse(st.ID)
		if err != nil {
			return err
		}
		if err := q.InsertStore(ctx, sqlc.InsertStoreParams{
			ID: pgtype.UUID{Bytes: sid, Valid: true},
			SapCode: st.SapCode, Name: st.Name, Address: st.Address, City: st.City,
			Longitude: st.Longitude, Latitude: st.Latitude, Source: st.Source,
		}); err != nil {
			return fmt.Errorf("seed магазина %s: %w", st.SapCode, err)
		}
		totalStores++

		for i, c := range demoCategories {
			if err := q.InsertCategory(ctx, sqlc.InsertCategoryParams{
				ID: c.ID, StoreID: pgtype.UUID{Bytes: sid, Valid: true},
				ParentID: c.ParentID, Name: c.Name, SortOrder: int32(i),
				ImageUrl: nil, Source: domain.SourceDemo,
			}); err != nil {
				return fmt.Errorf("seed категории %s: %w", c.ID, err)
			}
		}

		plu := 100000
		barcode := 4600000000000
		for _, t := range demoTemplates {
			for bi, brand := range t.brands {
				for si, sz := range t.sizes {
					plu++
					barcode++
					p := buildProduct(t, brand, bi, sz, si, fmt.Sprintf("%d", plu),
						fmt.Sprintf("%d", barcode))
					pid, err := uuid.NewRandom()
					if err != nil {
						return err
					}
					attrs := []byte(p.Attributes)
					if err := q.InsertProduct(ctx, sqlc.InsertProductParams{
						ID:              pgtype.UUID{Bytes: pid, Valid: true},
						StoreID:         pgtype.UUID{Bytes: sid, Valid: true},
						Plu:             p.PLU,
						Name:            p.Name,
						CategoryID:      p.CategoryID,
						Brand:           p.Brand,
						PriceKopecks:    int32(p.PriceKopecks),
						OldPriceKopecks: toI32(p.OldPriceKopecks),
						WeightG:         toI32(p.WeightG),
						VolumeMl:        toI32(p.VolumeML),
						ImageUrl:        p.ImageURL,
						Description:     p.Description,
						Purpose:         p.Purpose,
						Attributes:      attrs,
						Source:          domain.SourceDemo,
					}); err != nil {
						return fmt.Errorf("seed товара %s: %w", p.Name, err)
					}
					totalProducts++
				}
			}
		}
	}

	log.Info("demo_catalog_seeded",
		"stores", totalStores,
		"categories", len(demoCategories)*totalStores,
		"products", totalProducts,
		"source", domain.SourceDemo)
	return nil
}

// sizeSpec — размер упаковки: количество и единица (g/ml).
type sizeSpec struct {
	amount  int
	unit    string // "g" | "ml"
	priceK  int    // цена за эту упаковку, копейки
}

// tmpl — шаблон товара: расширяется в бренды × размеры.
type tmpl struct {
	categoryID string
	purpose    string
	base       string   // базовое название
	brands     []string
	sizes      []sizeSpec
	desc       string
}

func buildProduct(t tmpl, brand string, brandIdx int, sz sizeSpec, sizeIdx int, plu, barcode string) domain.Product {
	// Название: «Бренд База, 900 мл».
	var label string
	switch sz.unit {
	case "ml":
		if sz.amount >= 1000 && sz.amount%1000 == 0 {
			label = fmt.Sprintf("%d л", sz.amount/1000)
		} else {
			label = fmt.Sprintf("%d мл", sz.amount)
		}
	case "pc":
		label = fmt.Sprintf("%d шт", sz.amount)
	default:
		if sz.amount >= 1000 && sz.amount%1000 == 0 {
			label = fmt.Sprintf("%.1f кг", float64(sz.amount)/1000)
		} else {
			label = fmt.Sprintf("%d г", sz.amount)
		}
	}
	name := fmt.Sprintf("%s %s, %s", brand, t.base, label)

	// Детерминированное «разнообразие» цен между брендами (±6%).
	price := sz.priceK * (100 + (brandIdx*7)%13) / 100
	price = price / 10 * 10

	p := domain.Product{
		PLU:         plu,
		Name:        name,
		CategoryID:  t.categoryID,
		Brand:       brand,
		PriceKopecks: price,
		Description: t.desc,
		Purpose:     t.purpose,
		Source:      domain.SourceDemo,
	}
	attrs, err := json.Marshal(map[string]string{
		"barcode": barcode,
		"size":    fmt.Sprintf("%d %s", sz.amount, sz.unit),
	})
	if err == nil {
		p.Attributes = attrs
	}
	switch sz.unit {
	case "ml":
		v := sz.amount
		p.VolumeML = &v
	case "pc":
		// штучный товар — вес не задан, в attributes хранится количество
	default:
		w := sz.amount
		p.WeightG = &w
	}
	// У части товаров — старая цена (скидка), честно помечаем old_price.
	if sizeIdx == len(t.sizes)-1 && len(t.sizes) > 1 && brandIdx%2 == 1 {
		old := price + price/8
		old = old / 10 * 10
		p.OldPriceKopecks = &old
	}
	return p
}

// ---------------------------------------------------------------------------
// Магазины
// ---------------------------------------------------------------------------

var demoStores = []domain.Store{
	{ID: "11111111-1111-1111-1111-111111111101", SapCode: "2001", Name: "Пятёрочка, ул. Тверская, 12", Address: "г. Москва, ул. Тверская, 12", City: "Москва", Longitude: f64(37.6155), Latitude: f64(55.7570), Source: domain.SourceDemo},
	{ID: "11111111-1111-1111-1111-111111111102", SapCode: "2002", Name: "Пятёрочка, пр. Невский, 45", Address: "г. Санкт-Петербург, пр. Невский, 45", City: "Санкт-Петербург", Longitude: f64(30.3609), Latitude: f64(59.9380), Source: domain.SourceDemo},
	{ID: "11111111-1111-1111-1111-111111111103", SapCode: "2003", Name: "Пятёрочка, ул. Баумана, 7", Address: "г. Казань, ул. Баумана, 7", City: "Казань", Longitude: f64(49.1064), Latitude: f64(55.7887), Source: domain.SourceDemo},
	{ID: "11111111-1111-1111-1111-111111111104", SapCode: "2004", Name: "Пятёрочка, ул. Ленина, 30", Address: "г. Новосибирск, ул. Ленина, 30", City: "Новосибирск", Longitude: f64(82.9358), Latitude: f64(55.0302), Source: domain.SourceDemo},
	{ID: "11111111-1111-1111-1111-111111111105", SapCode: "2005", Name: "Пятёрочка, ул. Малышева, 51", Address: "г. Екатеринбург, ул. Малышева, 51", City: "Екатеринбург", Longitude: f64(60.5975), Latitude: f64(56.8360), Source: domain.SourceDemo},
	{ID: "11111111-1111-1111-1111-111111111106", SapCode: "2006", Name: "Пятёрочка, ул. Красная, 122", Address: "г. Краснодар, ул. Красная, 122", City: "Краснодар", Longitude: f64(38.9753), Latitude: f64(45.0355), Source: domain.SourceDemo},
}

func f64(v float64) *float64 { return &v }

// toI32 — конвертация *int → *int32 для sqlc-параметров.
func toI32(v *int) *int32 {
	if v == nil {
		return nil
	}
	n := int32(*v)
	return &n
}

// ---------------------------------------------------------------------------
// Категории
// ---------------------------------------------------------------------------

var demoCategories = []struct {
	ID       string
	ParentID *string
	Name     string
}{
	{ID: "moloko", Name: "Молочные продукты"},
	{ID: "syry", Name: "Сыры и масла"},
	{ID: "kislo", Name: "Кисломолочные продукты"},
	{ID: "yaytsa", Name: "Яйца"},
	{ID: "hleb", Name: "Хлеб и выпечка"},
	{ID: "myaso", Name: "Мясо и птица"},
	{ID: "kolbasa", Name: "Колбасы и деликатесы"},
	{ID: "ryba", Name: "Рыба и морепродукты"},
	{ID: "ovoshchi", Name: "Овощи"},
	{ID: "frukty", Name: "Фрукты и ягоды"},
	{ID: "krupy", Name: "Крупы и бобовые"},
	{ID: "makarony", Name: "Макароны"},
	{ID: "muka", Name: "Мука и сахар"},
	{ID: "myaso-konservy", Name: "Мясные консервы"},
	{ID: "ryba-konservy", Name: "Рыбные консервы"},
	{ID: "ovoshchi-konservy", Name: "Овощные консервы"},
	{ID: "napitki", Name: "Напитки"},
	{ID: "voda", Name: "Вода"},
	{ID: "soki", Name: "Соки и морсы"},
	{ID: "kofe", Name: "Кофе"},
	{ID: "chai", Name: "Чай"},
	{ID: "sneki", Name: "Снеки и сухарики"},
	{ID: "pechenye", Name: "Печенье и вафли"},
	{ID: "sladosti", Name: "Шоколад и конфеты"},
	{ID: "morozhenoe", Name: "Мороженое"},
	{ID: "zamorozka", Name: "Замороженные продукты"},
	{ID: "ovoshchi-zamorozka", Name: "Замороженные овощи"},
	{ID: "bytovaya-himiya", Name: "Бытовая химия"},
	{ID: "gigiena", Name: "Гигиена"},
	{ID: "detskoe", Name: "Детское питание"},
	{ID: "hlopkovye", Name: "Хлопья и мюсли"},
}
