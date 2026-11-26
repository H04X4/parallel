/**
 * Типы REST API PARALLEL — строго по docs/API.md.
 * Все ответы обёрнуты: { data } | { error: { code, message } }.
 * Денежные суммы — в копейках, вес — в граммах, объём — в мл.
 */

// ── Общее ────────────────────────────────────────────────────────────

export interface ApiErrorBody {
  code: string;
  message: string;
}

export type ApiEnvelope<T> = { data: T; error?: never } | { data?: never; error: ApiErrorBody };

/** Источник данных: live — внешний API Пятёрочки, demo — демонстрационный каталог. */
export type DataSource = 'live' | 'demo' | 'verified';

export type Status = { status: string };

// ── Auth (8081) ──────────────────────────────────────────────────────

export interface User {
  id: string;
  display_name: string;
  is_guest: boolean;
  created_at: string;
}

export interface Tokens {
  access_token: string;
  refresh_token: string;
  /** ISO8601 */
  expires_at: string;
  token_type: string;
}

export interface AuthResult {
  user: User;
  tokens: Tokens;
}

export interface RegisterInput {
  email: string;
  password: string;
  display_name: string;
}

export interface LoginInput {
  email: string;
  password: string;
}

// ── User / Profile (8082) ────────────────────────────────────────────

export interface ProfileRestrictions {
  exclude_categories: string[];
  max_budget_kopecks: number | null;
}

export interface ProfileOptimizationSettings {
  default_mode: OptimizationMode;
  max_substitution_pct: number;
}

export interface Profile {
  user_id: string;
  first_name: string;
  last_name: string;
  city: string;
  favorite_brands: string[];
  restrictions: ProfileRestrictions;
  optimization_settings: ProfileOptimizationSettings;
  onboarding_completed: boolean;
}

// ── Catalog (8083) ───────────────────────────────────────────────────

export interface CatalogStatus {
  source: DataSource;
  last_sync_at: string | null;
  note: string;
}

export interface Store {
  id: string;
  sap_code: string;
  name: string;
  address: string;
  city: string;
  longitude: number | null;
  latitude: number | null;
  source: DataSource;
}

export interface Category {
  id: string;
  parent_id: string | null;
  name: string;
  image_url: string | null;
  sort_order: number;
}

/** Роль товара в корзине для сопоставимости замен. */
export type Purpose =
  | 'milk'
  | 'bread'
  | 'meat'
  | 'fish'
  | 'cheese'
  | 'yogurt'
  | 'vegetable'
  | 'fruit'
  | 'grain'
  | 'pasta'
  | 'sauce'
  | 'beverage'
  | 'coffee'
  | 'tea'
  | 'snack'
  | 'frozen'
  | 'household'
  | 'hygiene'
  | 'other';

export type ProductSort = 'price_asc' | 'price_desc' | 'name' | 'popular';

export interface Product {
  id: string;
  plu: string;
  name: string;
  category_id: string;
  brand: string | null;
  /** копейки */
  price_kopecks: number;
  old_price_kopecks: number | null;
  weight_g: number | null;
  volume_ml: number | null;
  image_url: string | null;
  description: string;
  purpose: Purpose | null;
  attributes: Record<string, unknown> | null;
  source: DataSource;
  price_updated_at: string | null;
}

export interface ProductsPage {
  items: Product[];
  total: number;
  source: DataSource;
  price_updated_at: string | null;
}

export interface StoreProductsParams {
  category_id?: string;
  q?: string;
  limit?: number;
  offset?: number;
  sort?: ProductSort;
}

export interface StoresParams {
  city?: string;
  q?: string;
  lat?: number;
  lon?: number;
  limit?: number;
}

// ── Basket (8084) ────────────────────────────────────────────────────

export type BasketStatus = 'active' | 'archived' | 'draft';

export interface BasketItem {
  id: string;
  basket_id: string;
  product_id: string | null;
  name: string;
  brand: string | null;
  qty: number;
  unit_price_kopecks: number;
  weight_g: number | null;
  /** позиция с locked=true никогда не заменяется алгоритмом */
  locked: boolean;
  sort_order: number;
}

export interface BasketTotals {
  total_kopecks: number;
  weight_g: number;
  items_count: number;
  positions_count: number;
}

export interface Basket {
  id: string;
  user_id: string;
  title: string | null;
  store_id: string | null;
  origin: string | null;
  status: BasketStatus;
  last_mode: OptimizationMode | null;
  items: BasketItem[];
  totals: BasketTotals;
  created_at: string;
  updated_at: string;
}

export interface CreateBasketInput {
  title?: string;
  store_id?: string;
  origin?: string;
}

export interface AddBasketItemInput {
  product_id: string;
  qty?: number;
}

export interface UpdateBasketItemInput {
  qty?: number;
  locked?: boolean;
}

// ── Optimization (8085) ──────────────────────────────────────────────

export type OptimizationMode =
  | 'economy'
  | 'balance'
  | 'light'
  | 'zero_waste'
  | 'favorite_brands'
  | 'social'
  | 'custom';

export interface OptimizeConstraints {
  max_budget_kopecks?: number;
  max_weight_g?: number;
  keep_brands?: string[];
  exclude_purposes?: Purpose[];
  max_substitution_pct?: number;
  min_qty_preserved?: boolean;
  recipient_count?: number;
}

export interface OptimizeInput {
  basket_id: string;
  mode: OptimizationMode;
  goal?: string;
  constraints?: OptimizeConstraints;
  candidate_limit?: number;
}

export interface RecomputeInput {
  run_id: string;
  locked_product_ids: string[];
}

export type RunStatus = 'ok' | 'partial' | 'infeasible';

export interface RunTotals {
  total_kopecks: number;
  weight_g: number;
  positions_count: number;
  items_count: number;
}

export interface VariantItem {
  product_id: string;
  name: string;
  qty: number;
  unit_price_kopecks: number;
  replaced_from: string | null;
  reason: string | null;
  locked: boolean;
}

export interface Replacement {
  item_id: string;
  from_product_id: string;
  to_product_id: string;
  from_name: string;
  to_name: string;
  savings_kopecks: number;
  reason: string;
}

export interface Variant {
  key: string;
  title: string;
  total_kopecks: number;
  savings_kopecks: number;
  savings_pct: number;
  weight_g?: number;
  items_count?: number;
  replacements_count: number;
  items?: VariantItem[];
  replacements?: Replacement[];
  constraints_ok: boolean;
  notes?: string[];
  coverage?: { requested: number; sets: number; cost_kopecks: number; remaining_kopecks: number };
}

export interface Tradeoff {
  axis: string;
  delta: number;
  note: string;
}

export interface Run {
  id: string;
  basket_id: string;
  mode: OptimizationMode;
  status: RunStatus;
  original: RunTotals;
  variants: Variant[];
  tradeoffs: Tradeoff[];
  unfulfilled: string[];
  created_at: string;
}

export interface SavedRun {
  id?: string;
  label?: string;
  variant_key?: string;
  run_id?: string;
  created_at?: string;
}

// ── Receipt (8086) ───────────────────────────────────────────────────

export type ReceiptStatus = 'processing' | 'needs_review' | 'parsed' | 'failed';

export interface ReceiptItem {
  id: string;
  position: number;
  raw_name: string;
  qty: number;
  price_kopecks: number;
  matched_product_id: string | null;
  match_confidence: number | null;
  corrected: boolean;
}

export interface Receipt {
  id: string;
  store_name: string;
  purchased_at: string;
  total_kopecks: number;
  status: ReceiptStatus;
  method: string;
  items: ReceiptItem[];
  created_at: string;
}

// ── Charity (8087) ───────────────────────────────────────────────────

export interface CharityStatus {
  demo_mode: boolean;
  note: string;
}

export interface Need {
  id: string;
  title: string;
  category: string;
  region: string;
  organization: string;
  recipients: number;
  min_basket_kopecks: number;
  required_categories: string[];
  priority: string;
  source: DataSource;
}

export interface CharityPlanVariant {
  [key: string]: unknown;
}

export interface CharityPlan {
  covered_needs: number;
  covered_recipients: number;
  remaining_kopecks: number;
  efficiency_pct: number;
  variants: CharityPlanVariant[];
  unfulfilled: string[];
}

export interface CharityBudget {
  id: string;
  name: string;
  amount_kopecks: number;
  recipients: number;
  required_categories: string[];
  restrictions: string | null;
  created_at?: string;
}

export interface CreateBudgetInput {
  name: string;
  amount_kopecks: number;
  recipients: number;
  required_categories: string[];
  restrictions?: string;
}

// ── Analytics (8088) ─────────────────────────────────────────────────

export interface SavingsDay {
  day: string;
  saved_kopecks: number;
  runs_count: number;
}

export interface Savings {
  days: SavingsDay[];
  total_saved_kopecks: number;
}

export interface ReplacementStat {
  purpose: string;
  replacements: number;
  avg_savings_pct: number;
}

export type AnalyticsEventType =
  | 'basket_created'
  | 'optimization_run'
  | 'basket_saved'
  | 'receipt_parsed'
  | 'charity_plan_built'
  | 'substitution_blocked';

export interface AnalyticsEvent {
  type: AnalyticsEventType;
  payload: Record<string, unknown>;
  /** ISO8601 */
  created_at: string;
}
