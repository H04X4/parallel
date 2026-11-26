import { useState } from 'react';
import { Image, StyleSheet, Text, View } from 'react-native';

const photos = {
  milk: require('../../../assets/products/milk.png'),
  bread: require('../../../assets/products/bread.png'),
  meat: require('../../../assets/products/meat.png'),
  fish: require('../../../assets/products/fish.png'),
  cheese: require('../../../assets/products/cheese.png'),
  yogurt: require('../../../assets/products/milk.png'),
  vegetable: require('../../../assets/products/vegetable.png'),
  fruit: require('../../../assets/products/fruit.png'),
  grain: require('../../../assets/products/grain.png'),
  pasta: require('../../../assets/products/grain.png'),
  sauce: require('../../../assets/products/canned.png'),
  beverage: require('../../../assets/products/beverage.png'),
  coffee: require('../../../assets/products/coffee.png'),
  tea: require('../../../assets/products/coffee.png'),
  snack: require('../../../assets/products/snack.png'),
  sweets: require('../../../assets/products/snack.png'),
  frozen: require('../../../assets/products/frozen.png'),
  household: require('../../../assets/products/household.png'),
  hygiene: require('../../../assets/products/hygiene.png'),
  butter: require('../../../assets/products/butter.png'),
  canned: require('../../../assets/products/canned.png'),
  other: require('../../../assets/products/other.png'),
};

const names: [RegExp, keyof typeof photos][] = [
  [/сгущ[её]н|молок|сливк|сметан/, 'milk'], [/йогурт|кефир|творог|ряженк/, 'yogurt'],
  [/куриц|курин|говядин|свинин|колбас|фарш/, 'meat'], [/лосос|рыб|сел[ье]д|минтай/, 'fish'],
  [/хлеб|лаваш|батон(?!чик)|булоч/, 'bread'], [/сыр(?!ок)/, 'cheese'],
  [/греч|овсян|перлов|пшено|рис /, 'grain'], [/макарон|спагетти|вермишел/, 'pasta'],
  [/чай|кофе|какао/, 'coffee'], [/сок|вода|морс|напиток|газиров/, 'beverage'],
  [/картофел|томат|огур|капуст|морков|св[её]кл/, 'vegetable'],
  [/яблок|виноград|банан|мандарин|груш|апельсин/, 'fruit'],
  [/пельмен|вареник|заморож|морожен/, 'frozen'], [/майонез|соус|кетчуп/, 'sauce'],
  [/печень|вафл|шоколад|конфет|чипс/, 'snack'], [/яйц|масло сливочное/, 'butter'],
];

export function ProductPhoto({ name, purpose, url, compact }: {
  name: string; purpose?: string | null; url?: string | null; compact?: boolean;
}) {
  const [failed, setFailed] = useState<string>();
  const match = names.find(([pattern]) => pattern.test(name.toLowerCase()))?.[1];
  const category = purpose && purpose !== 'other' && Object.hasOwn(photos, purpose)
    ? purpose as keyof typeof photos : match ?? 'other';
  const actual = !!url && url !== failed;
  return (
    <View style={[styles.frame, compact && styles.compact]}>
      <Image accessible={false} accessibilityIgnoresInvertColors resizeMode="contain"
        testID={compact ? 'basket-product-photo' : 'feed-product-photo'}
        source={actual ? { uri: url } : photos[category]}
        onError={actual ? () => setFailed(url) : undefined}
        style={compact ? styles.thumbnail : styles.photo} />
      {!actual && !compact && <Text style={styles.example}>Пример фото</Text>}
    </View>
  );
}

const styles = StyleSheet.create({
  frame: { width: '100%', aspectRatio: 1, padding: 8, alignItems: 'center', justifyContent: 'center',
    borderRadius: 12, borderWidth: 1, borderColor: '#dde6d9', backgroundColor: '#f3f6f0', overflow: 'hidden' },
  example: { position: 'absolute', top: 5, left: 5, paddingHorizontal: 4, paddingVertical: 2,
    backgroundColor: '#ffffff', borderRadius: 4, color: '#4f6255', fontSize: 10, fontWeight: '600' },
  compact: { width: 62, height: 62, padding: 4, flexShrink: 0 },
  photo: { width: '100%', height: '100%' },
  thumbnail: { width: 54, height: 54 },
});
