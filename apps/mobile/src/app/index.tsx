import { Feather } from '@expo/vector-icons';
import type { OptimizationMode, Product, Run, Variant } from '@parallel/types';
import { Head } from 'expo-router/head';
import { type ComponentProps, type ComponentRef, type ReactNode, useEffect, useRef, useState } from 'react';
import {
  ActivityIndicator, Pressable, ScrollView, Text, TextInput, useWindowDimensions, View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { palette, s } from '../features/planner/styles';
import { ProductPhoto } from '../features/planner/ProductPhoto';
import { usePlanner } from '../features/planner/usePlanner';

type Icon = ComponentProps<typeof Feather>['name'];
const money = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', minimumFractionDigits: 0, maximumFractionDigits: 2 });
const rub = (kopecks: number) => money.format(kopecks / 100);
const modes: { id: OptimizationMode; title: string; note: string }[] = [
  { id: 'economy', title: 'Экономия', note: 'Сопоставимые товары с меньшей ценой за корзину.' },
  { id: 'balance', title: 'Баланс', note: 'Учитываем цену, вес и цену за единицу.' },
  { id: 'light', title: 'Меньше вес', note: 'Подбираем более лёгкие сопоставимые товары.' },
  { id: 'social', title: 'Набор помощи', note: 'Соберите один набор. Посчитаем, сколько будет стоить такой же набор для каждого получателя.' },
];
function Action({
  children, icon, onPress, tone, disabled, label, selected, testID,
}: {
  children?: ReactNode; icon?: Icon; onPress: () => void; tone?: 'primary' | 'lime';
  disabled?: boolean; label?: string; selected?: boolean; testID?: string;
}) {
  return (
    <Pressable
      accessibilityRole="button" accessibilityLabel={label ?? (typeof children === 'string' ? children : undefined)} accessibilityState={{ disabled, selected }}
      testID={testID} disabled={disabled} onPress={onPress}
      style={({ pressed }) => [s.action, tone === 'primary' && s.primary, tone === 'lime' && s.lime,
        selected && s.selected, disabled && s.disabled, pressed && s.pressed]}
    >
      {icon && <Feather name={icon} size={16} color={tone === 'primary' ? palette.white : palette.ink} />}
      {children && <Text style={[s.actionText, tone === 'primary' && s.actionWhite]}>{children}</Text>}
    </Pressable>
  );
}

function Empty({ title, note }: { title: string; note: string }) {
  return <View style={s.empty}><Text style={s.strong}>{title}</Text><Text style={s.muted}>{note}</Text></View>;
}

function ProductTile({ product, add, disabled, columns }: {
  product: Product; add: () => void; disabled: boolean; columns: number;
}) {
  return (
    <View style={[s.product, { flexBasis: columns === 4 ? '24%' : columns === 3 ? '31%' : '47%', flexGrow: 1 }]}>
      <ProductPhoto name={product.name} purpose={product.purpose} url={product.image_url} />
      <Text style={s.productName} numberOfLines={3}>{product.name}</Text>
      <View style={s.productPriceRow}>
        <Text style={s.productPrice}>{rub(product.price_kopecks)}</Text>
        <Action icon="plus" tone="lime" disabled={disabled} onPress={add} label={`Добавить ${product.name}`} />
      </View>
    </View>
  );
}

function Result({ run, saved, pending, save }: {
  run: Run; saved: string[]; pending: boolean; save: (variant: Variant) => void;
}) {
  const original = run.variants.find((variant) => variant.key === 'original');
  const alternatives = run.variants.filter((variant) => variant.key !== 'original');
  return (
    <View style={s.list} accessibilityLiveRegion="polite" testID="optimization-result">
      <Text accessibilityRole="header" style={s.h3}>Сравнение вариантов</Text>
      <Text style={s.muted}>Исходная корзина · {rub(run.original.total_kopecks)}</Text>
      {alternatives.length === 0 && (
        <Text style={s.strong}>
          {original?.constraints_ok === false ? 'Исходная корзина вне заданных условий' : 'Состав корзины сохранён'}
        </Text>
      )}
      {run.unfulfilled?.map((text) => <Text style={s.warning} key={text}>{text}</Text>)}
      {alternatives.map((variant) => (
        <View key={variant.key} style={s.result}>
          <View style={s.spread}>
            <Text style={[s.strong, s.stretch]}>{variant.title}</Text>
            <Text style={s.strong}>{rub(variant.total_kopecks)}</Text>
          </View>
          <Text style={variant.constraints_ok ? s.muted : s.warning}>
            {variant.constraints_ok ? 'Условия соблюдены' : 'Условия не выполнены'}
            {variant.savings_kopecks > 0 ? ` · экономия ${rub(variant.savings_kopecks)}`
              : variant.savings_kopecks < 0 ? ` · дороже на ${rub(-variant.savings_kopecks)}` : ' · цена без изменений'}
          </Text>
          {run.mode === 'light' && variant.weight_g !== undefined && (
            <Text style={s.muted}>Расчётный вес · {run.original.weight_g} → {variant.weight_g} г</Text>
          )}
          {variant.coverage && <View style={s.list}>
            <Text style={s.strong}>{variant.coverage.sets} наборов · {rub(variant.coverage.cost_kopecks)}</Text>
            <Text style={s.muted}>Остаток бюджета {rub(variant.coverage.remaining_kopecks)}</Text>
          </View>}
          {variant.notes?.map((note) => <Text key={note} style={s.muted}>{note}</Text>)}
          {variant.replacements?.map((replace, index) => (
            <View style={s.replacement} key={`${replace.from_product_id}-${index}`}>
              <Text style={s.small}>{replace.from_name}</Text>
              <Text style={s.strong}>{replace.to_name}</Text>
              <Text style={s.muted}>{replace.reason}</Text>
            </View>
          ))}
          {!variant.replacements_count && <Text style={s.muted}>Состав без замен</Text>}
          <Action icon={saved.includes(variant.key) ? 'check' : 'bookmark'} disabled={pending || saved.includes(variant.key)} onPress={() => save(variant)}>
            {saved.includes(variant.key) ? 'Сохранено' : 'Сохранить вариант'}
          </Action>
        </View>
      ))}
    </View>
  );
}

export default function Planner() {
  const p = usePlanner();
  const { width: viewportWidth } = useWindowDimensions();
  const [hydrated, setHydrated] = useState(false);
  useEffect(() => setHydrated(true), []);
  const width = hydrated ? viewportWidth : 1440;
  const compact = width < 650;
  const scroll = useRef<ComponentRef<typeof ScrollView>>(null);
  const [tab, setTab] = useState<'feed' | 'basket'>('feed');
  const [storeOpen, setStoreOpen] = useState(false);
  const [mode, setMode] = useState<OptimizationMode>('economy');
  const [budget, setBudget] = useState('');
  const [recipients, setRecipients] = useState('1');
  const basket = p.basket;
  const basketTotal = basket?.totals.total_kopecks ?? 0;
  const safeCount = basket?.items.length ?? 0;
  const source = p.store?.source;
  const pageNumber = Math.floor(p.offset / p.pageSize) + 1;
  const pageCount = Math.max(1, Math.ceil(p.page.total / p.pageSize));

  function openTab(next: 'feed' | 'basket') {
    if (next === tab) return;
    setTab(next);
    scroll.current?.scrollTo({ y: 0, animated: false });
  }

  return (
    <SafeAreaView style={s.page}>
      <Head>
        <title>PARALLEL — планировщик покупок</title>
        <meta name="description" content="Соберите продуктовую корзину, сравните цены и подберите равноценные замены." />
      </Head>
      <ScrollView ref={scroll} keyboardShouldPersistTaps="handled" contentContainerStyle={s.scrollContent}>
        <View style={[s.frame, compact && s.mobileGutter]}>
          <View style={s.workspace}>
            {tab === 'feed' && <View style={[s.catalog, compact && s.panelMobile]}>
              <View style={s.wrap}>
                <Text accessibilityRole="header" aria-level={1} style={[s.sectionTitle, s.stretch]}>Лента товаров</Text>
                <Action icon="map-pin" onPress={() => setStoreOpen(!storeOpen)} disabled={p.pending || !p.stores.length}>
                  {p.store?.city ?? 'Магазин'}
                </Action>
              </View>
              <View style={s.notice}>
            <Feather name={source === 'live' ? 'database' : 'info'} size={16} color={palette.pine} />
            <Text style={s.strong}>{source === 'live' ? 'Данные «Пятёрочки»' : source === 'demo' ? 'Демонстрационный каталог' : 'Источник каталога'}</Text>
            <Text style={s.muted}>{source === 'demo'
              ? 'Цены и фотографии приведены для примера.'
              : source === 'live' ? (p.status?.last_sync_at
                ? `Снимок от ${new Date(p.status.last_sync_at).toLocaleDateString('ru-RU')}`
                : 'Снимок каталога магазина.') : 'Проверяем доступность данных.'}</Text>
          </View>
              {storeOpen && (
                <View style={s.empty}>
                  <Text style={s.muted}>{p.store?.address}</Text>
                  {basket?.items.length ? <Text style={s.small}>При смене магазина начнётся новая корзина.</Text> : null}
                  <View style={s.wrap}>{p.stores.map((store) => (
                    <Action key={store.id} selected={p.store?.id === store.id} onPress={() => { p.selectStore(store); setStoreOpen(false); }}>
                      {store.city}{store.source === 'live' ? ' · данные магазина' : ''}
                    </Action>
                  ))}</View>
                </View>
              )}
              <View style={s.search}>
                <Feather name="search" size={18} color={palette.muted} />
                <TextInput
                  value={p.q} onChangeText={p.setQ} placeholder="Название товара или бренд"
                  placeholderTextColor={palette.muted} accessibilityLabel="Поиск товаров"
                  autoCapitalize="none" style={s.searchInput} maxLength={80} testID="catalog-search"
                />
                {!!p.q && <Action icon="x" onPress={() => p.setQ('')} label="Очистить поиск" />}
              </View>
              {p.categories.length > 0 && (
                <ScrollView horizontal showsHorizontalScrollIndicator contentContainerStyle={s.categoryRail} keyboardShouldPersistTaps="handled">
                  <Action selected={!p.category} onPress={() => p.selectCategory('')}>Все товары</Action>
                  {p.categories.map((item) => (
                    <Action key={item.id} selected={p.category === item.id} onPress={() => p.selectCategory(item.id)}>{item.name}</Action>
                  ))}
                </ScrollView>
              )}
              {!p.loadingPage && !p.pageError && p.store && <Text style={s.muted}>{p.page.total} найдено</Text>}
              {!!p.error && <Text accessibilityRole="alert" style={s.error}>{p.error}</Text>}
              {!!p.notice && <Text accessibilityLiveRegion="polite" style={s.muted}>{p.notice}</Text>}
              {p.loading ? <ActivityIndicator color={palette.pine} accessibilityLabel="Загружаем магазины" />
                : p.bootstrapError ? <View style={s.list}><Text accessibilityRole="alert" style={s.error}>{p.bootstrapError}</Text><Action onPress={p.retry}>Повторить</Action></View>
                : !p.store ? <Empty title="Магазины пока недоступны" note="Обновите каталог чуть позже." />
                : p.loadingPage ? <ActivityIndicator color={palette.pine} accessibilityLabel="Загружаем товары" />
                : p.pageError ? <View style={s.list}><Text accessibilityRole="alert" style={s.error}>{p.pageError}</Text><Action onPress={p.retryPage}>Повторить</Action></View>
                : p.page.items.length === 0 ? <Empty title="Товары не найдены" note="Измените запрос или выберите другую категорию." />
                : <>
                    <View style={s.productGrid}>
                      {p.page.items.map((product) => <ProductTile product={product} key={product.id}
                        columns={width >= 1100 ? 4 : compact ? 2 : 3} add={() => p.addProduct(product.id)} disabled={p.pending} />)}
                    </View>
                    {pageCount > 1 && <View style={s.spread}>
                      <Action icon="chevron-left" label="Предыдущая страница" onPress={() => p.setOffset(Math.max(0, p.offset - p.pageSize))} disabled={pageNumber === 1} />
                      <Text style={s.muted}>Страница {pageNumber} из {pageCount}</Text>
                      <Action icon="chevron-right" label="Следующая страница" onPress={() => p.setOffset(p.offset + p.pageSize)} disabled={pageNumber === pageCount} />
                    </View>}
                  </>}
            </View>}

            {tab === 'basket' && <View style={[s.basket, s.basketScreen, compact && s.panelMobile]}>
              <View style={s.spread}>
                <Text accessibilityRole="header" aria-level={1} style={s.sectionTitle}>Корзина</Text>
                <Action icon="clock" label={p.history === null ? 'История расчётов' : 'Закрыть историю'} onPress={p.openHistory} disabled={p.pending} />
              </View>
              <View nativeID="parallel-glass-options" style={s.glassOptions}>
                <Text accessibilityRole="header" style={s.h3}>Условия подбора</Text>
                <View style={s.modeGrid}>
                  {modes.map((item) => (
                    <Pressable key={item.id} accessibilityRole="button" accessibilityLabel={item.title}
                      accessibilityState={{ selected: item.id === mode }} aria-pressed={item.id === mode}
                      style={({ pressed }) => [s.mode, item.id === mode && s.dockSelected, pressed && s.pressed]}
                      onPress={() => setMode(item.id)}>
                      <Text style={s.actionText}>{item.title}</Text>
                    </Pressable>
                  ))}
                </View>
                <Text style={s.muted}>{modes.find((item) => item.id === mode)?.note}</Text>
                {mode === 'social' && <>
                  <Text style={s.strong}>Получатели</Text>
                  <TextInput style={s.field} value={recipients} onChangeText={setRecipients} inputMode="numeric"
                    maxLength={5} accessibilityLabel="Число получателей" />
                </>}
                <Text style={s.strong}>{mode === 'social' ? 'Общий бюджет, ₽' : 'Бюджет, ₽ (по желанию)'}</Text>
                <TextInput style={s.field} value={budget} onChangeText={setBudget} placeholder="Например, 1 500"
                  placeholderTextColor={palette.muted} inputMode="decimal" maxLength={12} accessibilityLabel="Бюджет в рублях" testID="budget" />
                <Action tone="primary" icon="sliders" onPress={() => p.calculate(mode, budget, recipients)} disabled={!safeCount || p.pending}>
                  {p.pending ? 'Подождите…' : 'Сравнить варианты'}
                </Action>
              </View>
              {!safeCount && <Text style={s.muted}>Чтобы запустить расчёт, добавьте товар из ленты.</Text>}
              {!!p.error && <Text accessibilityRole="alert" style={s.error}>{p.error}</Text>}
              {!!p.notice && <Text accessibilityLiveRegion="polite" style={s.muted}>{p.notice}</Text>}
              {p.run && <Result run={p.run} saved={p.saved} pending={p.pending} save={p.saveVariant} />}
              {p.history !== null && <View style={s.list}>
                <Text accessibilityRole="header" style={s.h3}>История расчётов</Text>
                {!p.history.length && <Text style={s.muted}>Сохранённых расчётов пока нет.</Text>}
                {p.history.map((run) => <Action key={run.id} icon="arrow-up-right" disabled={p.pending} onPress={() => p.openRun(run.id)}>
                  {modes.find((item) => item.id === run.mode)?.title ?? run.mode} · {new Date(run.created_at).toLocaleString('ru-RU', { dateStyle: 'short', timeStyle: 'short' })}
                </Action>)}
              </View>}
              {!safeCount ? <Empty title="Корзина пока пуста" note="Добавьте товары. Чтобы сохранить конкретную позицию при замене, закрепите её." />
                : basket?.items.map((item) => (
                <View key={item.id} style={s.line}>
                  <View style={s.spread}>
                    <ProductPhoto name={item.name} purpose={p.basketProducts[item.product_id ?? '']?.purpose}
                      url={p.basketProducts[item.product_id ?? '']?.image_url} compact />
                    <View style={s.stretch}>
                      <Text style={s.strong}>{item.name}</Text>
                      {item.unit_price_kopecks != null && item.qty !== 1 &&
                        <Text style={s.small}>{rub(item.unit_price_kopecks)} × {item.qty}</Text>}
                    </View>
                    <Text style={s.productPrice}>{item.unit_price_kopecks == null
                      ? '—' : rub(Math.round(item.unit_price_kopecks * item.qty))}</Text>
                  </View>
                  <View style={s.spread}>
                    <View style={s.inline}>
                      <Action icon="minus" label={`Уменьшить количество: ${item.name}`} onPress={() => p.editItem(item, { qty: item.qty - 1 })} disabled={p.pending} />
                      <Text style={s.body}>{item.qty}</Text>
                      <Action icon="plus" label={`Увеличить количество: ${item.name}`} onPress={() => p.editItem(item, { qty: item.qty + 1 })} disabled={p.pending} />
                    </View>
                    <View style={s.inline}>
                      <Action icon={item.locked ? 'lock' : 'unlock'} selected={item.locked} label={`${item.locked ? 'Открепить' : 'Закрепить'} ${item.name}`} onPress={() => p.editItem(item, { locked: !item.locked })} disabled={p.pending} />
                      <Action icon="trash-2" label={`Удалить ${item.name}`} onPress={() => p.editItem(item, null)} disabled={p.pending} />
                    </View>
                  </View>
                </View>
                ))}
              {safeCount > 0 && <View style={s.spread}><Text style={s.strong}>Итого</Text><Text style={s.total}>{rub(basketTotal)}</Text></View>}
            </View>}
          </View>

        </View>
      </ScrollView>
      <View pointerEvents="box-none" style={s.dockPosition}>
        <View nativeID="parallel-glass-dock" accessibilityRole="navigation" accessibilityLabel="Основная навигация" style={s.dock}>
          <Pressable accessibilityRole="button" accessibilityState={{ selected: tab === 'feed' }} onPress={() => openTab('feed')}
            accessibilityLabel="Лента" style={({ pressed }) => [s.dockTab, tab === 'feed' && s.dockSelected, pressed && s.pressed]}>
            <Feather name="grid" size={19} color={palette.pine} />
            <Text style={s.dockLabel}>Лента</Text>
          </Pressable>
          <Pressable accessibilityRole="button" accessibilityState={{ selected: tab === 'basket' }} onPress={() => openTab('basket')}
            accessibilityLabel={safeCount ? `Корзина, позиций: ${safeCount}, ${rub(basketTotal)}` : 'Корзина'}
            style={({ pressed }) => [s.dockTab, tab === 'basket' && s.dockSelected, pressed && s.pressed]}>
            <Feather name="shopping-bag" size={19} color={palette.pine} />
            <View>
              <Text style={s.dockLabel}>Корзина</Text>
              {safeCount > 0 && <Text style={s.dockTotal}>{rub(basketTotal)}</Text>}
            </View>
            {safeCount > 0 && <View style={s.dockCount}><Text style={s.dockCountText}>{safeCount}</Text></View>}
          </Pressable>
        </View>
      </View>
    </SafeAreaView>
  );
}
