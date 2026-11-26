package application

import (
	"context"
	"errors"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/H04X4/parallel/pkg/svcclient"
	"github.com/H04X4/parallel/services/basket/internal/domain"
)

type Service struct {
	domain.Repository
	catalog *svcclient.Client
}

func New(repo domain.Repository, catalog *svcclient.Client) *Service {
	return &Service{Repository: repo, catalog: catalog}
}

func catalogError(err error) error {
	var response *svcclient.APIError
	if errors.As(err, &response) && response.Status == 404 {
		return domain.ErrNotFound
	}
	return domain.ErrCatalog
}

func (s *Service) checkStore(ctx context.Context, id uuid.UUID) error {
	if err := s.catalog.Get(ctx, "/v1/catalog/stores/"+id.String(), nil); err != nil {
		return catalogError(err)
	}
	return nil
}

func (s *Service) Create(ctx context.Context, user uuid.UUID, in domain.Create) (domain.Basket, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		in.Title = "Корзина"
	}
	if utf8.RuneCountInString(in.Title) > 100 {
		return domain.Basket{}, domain.ErrInvalid
	}
	if in.Origin == "" {
		in.Origin = "catalog"
	}
	switch in.Origin {
	case "catalog", "barcode", "receipt", "text", "saved":
	default:
		return domain.Basket{}, domain.ErrInvalid
	}
	if in.StoreID != nil {
		if err := s.checkStore(ctx, *in.StoreID); err != nil {
			return domain.Basket{}, err
		}
	}
	return s.Repository.Create(ctx, user, in)
}

func (s *Service) Edit(ctx context.Context, user, id uuid.UUID, in domain.Edit) (domain.Basket, error) {
	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" || utf8.RuneCountInString(title) > 100 {
			return domain.Basket{}, domain.ErrInvalid
		}
		in.Title = &title
	}
	if in.LastMode != nil {
		switch *in.LastMode {
		case "economy", "balance", "light", "zero_waste", "favorite_brands", "social", "custom":
		default:
			return domain.Basket{}, domain.ErrInvalid
		}
	}
	if in.StoreID != nil {
		if err := s.checkStore(ctx, *in.StoreID); err != nil {
			return domain.Basket{}, err
		}
	}
	return s.Repository.Edit(ctx, user, id, in)
}

func validQuantity(qty float64) bool {
	return qty >= 0.001 && qty <= 1000 && math.Abs(qty*1000-math.Round(qty*1000)) < 0.000001
}

func (s *Service) AddProduct(ctx context.Context, user, basketID, productID uuid.UUID, qty float64) (domain.Item, error) {
	if productID == uuid.Nil || !validQuantity(qty) {
		return domain.Item{}, domain.ErrInvalid
	}
	basket, err := s.Get(ctx, user, basketID)
	if err != nil {
		return domain.Item{}, err
	}
	if basket.StoreID == nil {
		return domain.Item{}, domain.ErrInvalid
	}
	var out struct {
		Product domain.Product `json:"product"`
	}
	path := "/v1/catalog/stores/" + basket.StoreID.String() + "/products/" + productID.String()
	if err := s.catalog.Get(ctx, path, &out); err != nil {
		return domain.Item{}, catalogError(err)
	}
	if out.Product.ID != productID || out.Product.Price == nil || out.Product.Name == "" {
		return domain.Item{}, domain.ErrCatalog
	}
	return s.Repository.Add(ctx, user, basketID, *basket.StoreID, out.Product, qty)
}

func (s *Service) UpdateItem(ctx context.Context, user, basketID, itemID uuid.UUID, in domain.ItemEdit) (domain.Item, error) {
	if (in.Qty == nil && in.Locked == nil) || (in.Qty != nil && !validQuantity(*in.Qty)) {
		return domain.Item{}, domain.ErrInvalid
	}
	return s.Repository.UpdateItem(ctx, user, basketID, itemID, in)
}
