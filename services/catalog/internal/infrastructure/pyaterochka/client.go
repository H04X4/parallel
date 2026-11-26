// Package pyaterochka reads the catalog endpoints documented by Open-Inflation.
package pyaterochka

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/H04X4/parallel/services/catalog/internal/domain"
)

type Client struct {
	http      *http.Client
	baseURL   string
	longitude *float64
	latitude  *float64
}

func New(longitude, latitude *float64) *Client {
	return &Client{
		http: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		baseURL: "https://5d.5ka.ru/api", longitude: longitude, latitude: latitude,
	}
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "PARALLEL-catalog/1.0")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("источник каталога вернул HTTP %d", resp.StatusCode)
	}
	const maxBody = 8 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return err
	}
	if len(body) > maxBody {
		return fmt.Errorf("ответ источника слишком большой")
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("источник вернул данные в другом формате: %w", err)
	}
	return nil
}

func (c *Client) Stores(ctx context.Context, _ string) ([]domain.Store, error) {
	if c.longitude == nil || c.latitude == nil {
		return nil, fmt.Errorf("координаты магазина для синхронизации не заданы")
	}
	params := url.Values{"lon": {strconv.FormatFloat(*c.longitude, 'f', -1, 64)},
		"lat": {strconv.FormatFloat(*c.latitude, 'f', -1, 64)}}
	var shop struct {
		Address string `json:"shop_address"`
		Code    string `json:"sap_code"`
	}
	if err := c.get(ctx, "/orders/v1/orders/stores/?"+params.Encode(), &shop); err != nil {
		return nil, err
	}
	if strings.TrimSpace(shop.Code) == "" || strings.TrimSpace(shop.Address) == "" {
		return nil, fmt.Errorf("в ответе источника отсутствует магазин")
	}
	city, _, _ := strings.Cut(shop.Address, ",")
	storeID := uuid.NewSHA1(uuid.NameSpaceURL, []byte("https://5ka.ru/stores/"+shop.Code))
	return []domain.Store{{ID: storeID.String(), SapCode: shop.Code, Name: "Пятёрочка", Address: shop.Address,
		City: city, Source: domain.SourceLive}}, nil
}

type rawCategory struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Image    *string       `json:"image_link"`
	Children []rawCategory `json:"categories"`
}

func (c *Client) Categories(ctx context.Context, sapCode string) ([]domain.Category, error) {
	path := "/catalog/v2/stores/" + url.PathEscape(sapCode) + "/categories?mode=store&include_restrict=true&include_subcategories=1"
	var raw []rawCategory
	if err := c.get(ctx, path, &raw); err != nil {
		return nil, err
	}
	var out []domain.Category
	seen := make(map[string]bool)
	var appendCategory func([]rawCategory, *string)
	appendCategory = func(categories []rawCategory, parent *string) {
		for _, category := range categories {
			if category.ID == "" || category.Name == "" || seen[category.ID] {
				continue
			}
			seen[category.ID] = true
			out = append(out, domain.Category{ID: category.ID, Name: category.Name, ParentID: parent,
				SortOrder: len(out), ImageURL: category.Image, Source: domain.SourceLive})
			appendCategory(category.Children, &category.ID)
		}
	}
	appendCategory(raw, nil)
	return out, nil
}

type rawProduct struct {
	PLU        json.Number `json:"plu"`
	Name       string      `json:"name"`
	Unit       string      `json:"uom"`
	Size       string      `json:"property_clarification"`
	Available  bool        `json:"is_available"`
	Restricted bool        `json:"has_age_restriction"`
	Prices     struct {
		Regular string `json:"regular"`
	} `json:"prices"`
	Images struct {
		Small []string `json:"small"`
	} `json:"image_links"`
}

func (c *Client) Products(ctx context.Context, sapCode, categoryID string, limit int) ([]domain.Product, error) {
	path := fmt.Sprintf("/catalog/v2/stores/%s/categories/%s/products?mode=store&include_restrict=true&limit=%d",
		url.PathEscape(sapCode), url.PathEscape(categoryID), limit)
	var raw struct {
		Products *[]rawProduct `json:"products"`
	}
	if err := c.get(ctx, path, &raw); err != nil {
		return nil, err
	}
	if raw.Products == nil {
		return nil, fmt.Errorf("в ответе источника отсутствует список товаров")
	}
	out := make([]domain.Product, 0, len(*raw.Products))
	for _, row := range *raw.Products {
		if value, ok := normalizeProduct(row); ok {
			out = append(out, value)
		}
	}
	return out, nil
}

var sizePattern = regexp.MustCompile(`^([0-9]+(?:[,.][0-9]+)?)\s*(г|кг|мл|л)$`)
var pricePattern = regexp.MustCompile(`^[0-9]{1,7}(?:\.[0-9]{1,2})?$`)

func normalizeProduct(row rawProduct) (domain.Product, bool) {
	sku, skuErr := row.PLU.Int64()
	if skuErr != nil || sku <= 0 || !row.Available || row.Restricted || row.Unit != "шт" ||
		strings.TrimSpace(row.Name) == "" || !pricePattern.MatchString(row.Prices.Regular) {
		return domain.Product{}, false
	}
	price, err := strconv.ParseFloat(row.Prices.Regular, 64)
	if err != nil || price <= 0 {
		return domain.Product{}, false
	}
	p := domain.Product{PLU: row.PLU.String(), Name: strings.TrimSpace(row.Name),
		PriceKopecks: int(math.Round(price * 100)), Source: domain.SourceLive}
	if len(row.Images.Small) > 0 {
		p.ImageURL = &row.Images.Small[0]
	}
	if matches := sizePattern.FindStringSubmatch(strings.TrimSpace(row.Size)); len(matches) == 3 {
		size, _ := strconv.ParseFloat(strings.ReplaceAll(matches[1], ",", "."), 64)
		if matches[2] == "кг" || matches[2] == "л" {
			size *= 1000
		}
		if size > 0 && size <= 1_000_000 {
			units := int(math.Round(size))
			if matches[2] == "л" || matches[2] == "мл" {
				p.VolumeML = &units
			} else {
				p.WeightG = &units
			}
		}
	}
	return p, true
}
