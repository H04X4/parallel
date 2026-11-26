// Package application — оркестратор Optimization Service:
// загрузка корзины → подбор кандидатов → алгоритм → сохранение → событие.
package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/H04X4/parallel/services/optimization/internal/algo"
	"github.com/H04X4/parallel/services/optimization/internal/domain"
	"github.com/H04X4/parallel/services/optimization/internal/infrastructure/clients"
)

// Repository — контур хранения запусков.
type Repository interface {
	SaveRun(userID, basketID, mode string, req domain.Request, run domain.Run) (string, time.Time, error)
	ListRuns(userID string, basketID *string, limit int) ([]domain.Run, error)
	FindRun(userID, runID string) (*domain.Run, error)
	SaveVariant(run *domain.Run, label string, variant domain.Variant) (string, time.Time, error)
	ListSavedVariants(userID, runID string) ([]domain.SavedVariant, error)
}

// Service — прикладной слой.
type Service struct {
	repo    Repository
	baskets clients.BasketClient
	catalog clients.CatalogClient
	events  clients.EventEmitter
	log     *slog.Logger
}

// NewService создаёт сервис.
func NewService(repo Repository, baskets clients.BasketClient, catalog clients.CatalogClient, events clients.EventEmitter, log *slog.Logger) *Service {
	return &Service{repo: repo, baskets: baskets, catalog: catalog, events: events, log: log}
}

// OptimizeInput — вход запуска алгоритма.
type OptimizeInput struct {
	UserID  string         `json:"-"`
	Request domain.Request `json:"request"`
}

// Optimize выполняет полный цикл расчёта и сохраняет запуск.
func (s *Service) Optimize(ctx context.Context, userID string, req domain.Request) (*domain.Run, error) {
	if userID == "" {
		return nil, domain.ErrInvalidInput
	}
	if !domain.ValidMode(req.Mode) {
		return nil, fmt.Errorf("%w: режим должен быть одним из economy|balance|light|zero_waste|favorite_brands|social|custom", domain.ErrInvalidInput)
	}
	if req.CandidateLimit <= 0 || req.CandidateLimit > 50 {
		req.CandidateLimit = 12
	}
	if req.Constraints.MaxBudgetKopecks < 0 || req.Constraints.MaxWeightG < 0 {
		return nil, fmt.Errorf("%w: бюджет и вес должны быть неотрицательными", domain.ErrInvalidInput)
	}
	if req.Constraints.RecipientCount < 0 || req.Constraints.RecipientCount > 10_000 ||
		(req.Constraints.RecipientCount > 0 && req.Mode != domain.ModeSocial) {
		return nil, fmt.Errorf("%w: число получателей должно быть от 1 до 10 000 для набора помощи", domain.ErrInvalidInput)
	}
	if req.Constraints.MaxSubstitutionPct < 0 || req.Constraints.MaxSubstitutionPct > 100 {
		return nil, fmt.Errorf("%w: max_substitution_pct должен быть в диапазоне 0..100", domain.ErrInvalidInput)
	}

	basket, err := s.baskets.GetBasket(ctx, userID, req.BasketID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrUpstreamDown, err)
	}
	if basket == nil || len(basket.Items) == 0 {
		return nil, domain.ErrEmptyBasket
	}

	// Собираем кандидатов по каждому уникальному товару (детерминированный порядок).
	candidates, err := s.collectCandidates(ctx, basket, req.CandidateLimit)
	if err != nil {
		return nil, err
	}

	run, err := algo.Solve(basket.Items, candidates, req)
	if err != nil {
		return nil, err
	}

	runID, createdAt, err := s.repo.SaveRun(userID, req.BasketID, req.Mode, req, run)
	if err != nil {
		return nil, err
	}
	run.ID = runID
	run.UserID = userID
	run.BasketID = req.BasketID
	run.CreatedAt = createdAt

	// Best-effort событие аналитики (не влияет на результат).
	if s.events != nil {
		best := 0
		bestPct := 0.0
		for _, v := range run.Variants {
			if v.SavingsKopecks > best {
				best = v.SavingsKopecks
			}
			if v.SavingsPct > bestPct {
				bestPct = v.SavingsPct
			}
		}
		s.events.Emit(ctx, userID, "optimization_run", map[string]any{
			"run_id":          runID,
			"basket_id":       req.BasketID,
			"mode":            req.Mode,
			"status":          run.Status,
			"savings_kopecks": best,
			"savings_pct":     bestPct,
			"variants_count":  len(run.Variants),
		})
	}
	return &run, nil
}

// Recompute пересчитывает запуск с учётом новых блокировок.
func (s *Service) Recompute(ctx context.Context, userID, runID string, lockedProductIDs []string) (*domain.Run, error) {
	prev, err := s.repo.FindRun(userID, runID)
	if err != nil {
		return nil, err
	}
	req := domain.Request{
		BasketID:    prev.BasketID,
		Mode:        prev.Mode,
		Goal:        prev.Goal,
		Constraints: prev.Constraints,
	}
	// Новые блокировки добавляются к уже действующим.
	for _, id := range lockedProductIDs {
		if id != "" && !contains(req.Constraints.LockedProductIDs, id) {
			req.Constraints.LockedProductIDs = append(req.Constraints.LockedProductIDs, id)
		}
	}
	return s.Optimize(ctx, userID, req)
}

// GetRun возвращает полный запуск.
func (s *Service) GetRun(userID, runID string) (*domain.Run, error) {
	return s.repo.FindRun(userID, runID)
}

// ListRuns возвращает историю запусков.
func (s *Service) ListRuns(userID string, basketID *string, limit int) ([]domain.Run, error) {
	return s.repo.ListRuns(userID, basketID, limit)
}

// SaveVariant сохраняет выбранный пользователем вариант.
func (s *Service) SaveVariant(userID, runID, label, variantKey string) (*domain.SavedVariant, error) {
	if label == "" {
		return nil, fmt.Errorf("%w: укажите название сохранённого варианта", domain.ErrInvalidInput)
	}
	run, err := s.repo.FindRun(userID, runID)
	if err != nil {
		return nil, err
	}
	var found *domain.Variant
	for i := range run.Variants {
		if run.Variants[i].Key == variantKey {
			found = &run.Variants[i]
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf("%w: вариант %q в этом запуске отсутствует", domain.ErrNotFound, variantKey)
	}
	id, createdAt, err := s.repo.SaveVariant(run, label, *found)
	if err != nil {
		return nil, err
	}
	if s.events != nil {
		s.events.Emit(context.Background(), userID, "basket_saved", map[string]any{
			"run_id": runID, "variant_key": variantKey, "savings_kopecks": found.SavingsKopecks,
		})
	}
	return &domain.SavedVariant{
		ID: id, RunID: runID, Label: label, VariantKey: found.Key, Variant: *found, CreatedAt: createdAt,
	}, nil
}

// ListSaved возвращает сохранённые варианты запуска.
func (s *Service) ListSaved(userID, runID string) ([]domain.SavedVariant, error) {
	return s.repo.ListSavedVariants(userID, runID)
}

// collectCandidates загружает кандидатов по всем товарам корзины параллельно.
func (s *Service) collectCandidates(ctx context.Context, basket *clients.Basket, limit int) (map[string][]domain.Product, error) {
	// Уникальные product_id в детерминированном порядке.
	ids := make([]string, 0, len(basket.Items))
	seen := make(map[string]struct{}, len(basket.Items))
	for _, it := range basket.Items {
		if it.ProductID == "" {
			continue
		}
		if _, ok := seen[it.ProductID]; ok {
			continue
		}
		seen[it.ProductID] = struct{}{}
		ids = append(ids, it.ProductID)
	}
	sort.Strings(ids)

	out := make(map[string][]domain.Product, len(ids))
	var mu sync.Mutex
	var wg sync.WaitGroup
	errCh := make(chan error, len(ids))
	sem := make(chan struct{}, 6) // не более 6 параллельных вызовов каталога

	for _, id := range ids {
		wg.Add(1)
		go func(pid string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			items, err := s.catalog.Substitutes(ctx, basket.StoreID, pid, limit)
			if err != nil {
				errCh <- err
				return
			}
			mu.Lock()
			out[pid] = items
			mu.Unlock()
		}(id)
	}
	wg.Wait()
	close(errCh)

	// Честность: если каталог не отвечает, отказываемся считать —
	// выдумывать кандидатов нельзя.
	for err := range errCh {
		return nil, fmt.Errorf("%w: %v", domain.ErrUpstreamDown, err)
	}
	return out, nil
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// ErrUpstream — прямая ссылка на доменную ошибку недоступности.
var ErrUpstream = domain.ErrUpstreamDown

// Ensure используется, чтобы errors.Is работал для обёрток.
func IsUpstream(err error) bool { return errors.Is(err, domain.ErrUpstreamDown) }
