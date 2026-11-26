import type {
  Basket, BasketItem, CatalogStatus, Category, OptimizationMode, Product, ProductsPage, Run, Store, Variant,
} from '@parallel/types';
import { useEffect, useRef, useState } from 'react';
import { APIError, privateRequest, request } from './api';

const basketKey = 'parallel.basket.v1';
const pageSize = 12;
const emptyPage: ProductsPage = { items: [], total: 0, source: 'demo', price_updated_at: null };

function rememberedBasket() {
  try { return globalThis.sessionStorage?.getItem(basketKey) ?? null; }
  catch { return null; }
}

function rememberBasket(id: string | null) {
  try {
    if (id) globalThis.sessionStorage?.setItem(basketKey, id);
    else globalThis.sessionStorage?.removeItem(basketKey);
  } catch {
    // The basket remains available in memory.
  }
}

function message(error: unknown) {
  return error instanceof Error ? error.message : 'Операция не выполнена. Повторите попытку.';
}

export function usePlanner() {
  const [stores, setStores] = useState<Store[]>([]);
  const [store, setStore] = useState<Store | null>(null);
  const [status, setStatus] = useState<CatalogStatus | null>(null);
  const [categories, setCategories] = useState<Category[]>([]);
  const [bootstrapError, setBootstrapError] = useState('');
  const [pageError, setPageError] = useState('');
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [loading, setLoading] = useState(true);
  const [loadingPage, setLoadingPage] = useState(true);
  const [pending, setPending] = useState(false);
  const actionInProgress = useRef(false);
  const [bootstrapKey, setBootstrapKey] = useState(0);
  const [pageKey, setPageKey] = useState(0);
  const [page, setPage] = useState(emptyPage);
  const [q, setQ] = useState('');
  const [query, setQuery] = useState('');
  const [category, setCategory] = useState('');
  const [offset, setOffset] = useState(0);
  const [basket, setBasket] = useState<Basket | null>(null);
  const [run, setRun] = useState<Run | null>(null);
  const [history, setHistory] = useState<Run[] | null>(null);
  const [saved, setSaved] = useState<string[]>([]);
  const storeId = store?.id;
  const liveBasketIDs = store?.source === 'live'
    ? basket?.items.map((item) => item.product_id).filter(Boolean).join(',') ?? ''
    : '';
  const [basketProducts, setBasketProducts] = useState<Record<string, Product>>({});

  useEffect(() => {
    if (!storeId || !liveBasketIDs) return;
    const controller = new AbortController();
    const ids = liveBasketIDs.split(',');
    async function loadPhotos() {
      for (let index = 0; index < ids.length && !controller.signal.aborted; index += 4) {
        const results = await Promise.allSettled(ids.slice(index, index + 4).map((id) =>
          request<{ product: Product }>(`/catalog/stores/${storeId}/products/${id}`, { signal: controller.signal })));
        if (controller.signal.aborted) return;
        setBasketProducts((previous) => {
          const updated = { ...previous };
          for (const result of results) {
            if (result.status === 'fulfilled') updated[result.value.product.id] = result.value.product;
          }
          return updated;
        });
      }
    }
    void loadPhotos();
    return () => controller.abort();
  }, [storeId, liveBasketIDs]);



  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setBootstrapError('');
    const options = { signal: controller.signal };
    const catalog = request<{ items: Store[] }>('/catalog/stores', options);
    const source = request<CatalogStatus>('/catalog/status', options).catch(() => null);
    const remembered = rememberedBasket();
    const existing = remembered
      ? privateRequest<{ basket: Basket }>(`/baskets/${remembered}`, options).catch((failure: unknown) => {
          if (failure instanceof APIError && failure.status === 404) rememberBasket(null);
          return null;
        })
      : Promise.resolve(null);
    void Promise.all([catalog, source, existing]).then(([list, catalogStatus, previous]) => {
      if (controller.signal.aborted) return;
      setStores(list.items);
      setStatus(catalogStatus);
      const selected = list.items.find((item) => item.id === previous?.basket.store_id)
        ?? list.items.find((item) => item.source === 'live')
        ?? list.items.find((item) => item.city === 'Екатеринбург') ?? list.items[0] ?? null;
      setStore(selected);
      if (previous?.basket.store_id === selected?.id) setBasket(previous?.basket ?? null);
    }).catch((failure: unknown) => {
      if (!controller.signal.aborted) setBootstrapError(message(failure));
    }).finally(() => {
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => controller.abort();
  }, [bootstrapKey]);

  useEffect(() => {
    if (!storeId) return;
    const controller = new AbortController();
    setCategories([]);
    void request<{ items: Category[] }>(`/catalog/stores/${storeId}/categories`, { signal: controller.signal })
      .then((result) => setCategories(result.items)).catch(() => {});
    return () => controller.abort();
  }, [storeId, pageKey]);

  useEffect(() => {
    const timer = setTimeout(() => {
      setOffset(0);
      setQuery(q.trim());
    }, 260);
    return () => clearTimeout(timer);
  }, [q]);

  useEffect(() => {
    if (!storeId) return;
    const controller = new AbortController();
    setLoadingPage(true);
    setPageError('');
    const params = new URLSearchParams({ limit: String(pageSize), offset: String(offset), sort: 'name' });
    if (query) params.set('q', query);
    if (category) params.set('category_id', category);
    void request<ProductsPage>(`/catalog/stores/${storeId}/products?${params}`, { signal: controller.signal })
      .then((result) => { if (!controller.signal.aborted) setPage(result); })
      .catch((failure: unknown) => { if (!controller.signal.aborted) setPageError(message(failure)); })
      .finally(() => { if (!controller.signal.aborted) setLoadingPage(false); });
    return () => controller.abort();
  }, [storeId, query, category, offset, pageKey]);

  function selectStore(next: Store) {
    if (pending || next.id === storeId) return;
    setBasket(null);
    rememberBasket(null);
    setRun(null);
    setHistory(null);
    setOffset(0);
    setCategory('');
    setPage(emptyPage);
    setError('');
    setNotice('');
    setStore(next);
  }

  async function action(task: () => Promise<void>) {
    if (actionInProgress.current) return;
    actionInProgress.current = true;
    setPending(true);
    setNotice('');
    setError('');
    try { await task(); }
    catch (failure) { setError(message(failure)); }
    finally {
      actionInProgress.current = false;
      setPending(false);
    }
  }

  function updateBasket(next: Basket) {
    setBasket(next);
    rememberBasket(next.id);
    setRun(null);
    setSaved([]);
  }

  async function loadBasket(id: string) {
    const result = await privateRequest<{ basket: Basket }>(`/baskets/${id}`);
    updateBasket(result.basket);
  }

  function addProduct(id: string) {
    if (!storeId) return;
    void action(async () => {
      let target = basket?.id;
      if (!target) {
        const created = await privateRequest<{ basket: Basket }>('/baskets', {
          method: 'POST',
          body: JSON.stringify({ store_id: storeId }),
        });
        target = created.basket.id;
        updateBasket(created.basket);
      }
      await privateRequest(`/baskets/${target}/items`, { method: 'POST', body: JSON.stringify({ product_id: id }) });
      await loadBasket(target);
      setNotice('Товар добавлен.');
    });
  }

  function editItem(item: BasketItem, change: { qty: number } | { locked: boolean } | null) {
    if (!basket) return;
    const target = basket.id;
    void action(async () => {
      const remove = change === null || ('qty' in change && change.qty <= 0);
      await privateRequest(`/baskets/${target}/items/${item.id}`, {
        method: remove ? 'DELETE' : 'PATCH',
        body: remove ? undefined : JSON.stringify(change),
      });
      await loadBasket(target);
    });
  }

  function calculate(mode: OptimizationMode, budget: string, recipientInput: string) {
    if (!basket) return;
    void action(async () => {
      const input = budget.replace(/\s+/g, "").replace(',', '.');
      if (input && !/^\d{1,6}(?:\.\d{1,2})?$/.test(input)) throw new Error('Укажите бюджет в рублях, до 999 999,99 ₽.');
      const max = Math.round(Number(input || 0) * 100);
      if (input && max === 0) throw new Error('Бюджет должен быть больше нуля.');
      if (mode === 'social' && !max) throw new Error('Укажите бюджет продуктового набора.');
      const recipients = Number(recipientInput);
      if (mode === 'social' && (!/^\d{1,5}$/.test(recipientInput) || recipients < 1 || recipients > 10_000)) {
        throw new Error('Укажите число получателей от 1 до 10 000.');
      }
      const result = await privateRequest<{ run: Run }>('/optimize', {
        method: 'POST',
        body: JSON.stringify({ basket_id: basket.id, mode, constraints: { max_budget_kopecks: max, min_qty_preserved: true, recipient_count: mode === 'social' ? recipients : undefined } }),
      });
      setRun(result.run);
      setSaved([]);
      setHistory(null);
    });
  }

  function saveVariant(variant: Variant) {
    if (!run || saved.includes(variant.key)) return;
    const target = run.id;
    void action(async () => {
      await privateRequest(`/runs/${target}/save`, {
        method: 'POST',
        body: JSON.stringify({ label: variant.title, variant_key: variant.key }),
      });
      setSaved((names) => [...names, variant.key]);
      setNotice('Вариант сохранён в истории расчётов.');
    });
  }

  function openHistory() {
    if (history !== null) { setHistory(null); return; }
    void action(async () => {
      const result = await privateRequest<{ items: Run[] }>('/runs?limit=12');
      setHistory(result.items);
    });
  }

  function openRun(id: string) {
    void action(async () => {
      const [result, alternatives] = await Promise.all([
        privateRequest<{ run: Run }>(`/runs/${id}`),
        privateRequest<{ items: { variant_key: string }[] }>(`/runs/${id}/saved`),
      ]);
      setRun(result.run);
      setSaved(alternatives.items.map((variant) => variant.variant_key));
    });
  }

  return {
    stores, store, status, categories, bootstrapError, pageError, error, notice, loading, loadingPage, pending,
    page, pageSize, offset, q, query, category, basket, basketProducts, run, history, saved,
    setQ, setOffset, selectStore, addProduct, editItem, calculate, saveVariant, openHistory, openRun,
    retry: () => setBootstrapKey((key) => key + 1),
    retryPage: () => setPageKey((key) => key + 1),
    selectCategory: (value: string) => { setOffset(0); setCategory(value); },
  };
}
