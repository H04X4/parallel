/** Единая система отступов: 4 / 8 / 12 / 16 / 24 / 32. */
export const space = {
  xs: 4,
  sm: 8,
  md: 12,
  lg: 16,
  xl: 24,
  xxl: 32,
} as const;

export type SpaceKey = keyof typeof space;

/** Радиусы скругления. */
export const radius = {
  sm: 6,
  md: 10,
  lg: 14,
  xl: 20,
  full: 999,
} as const;

export type RadiusKey = keyof typeof radius;

/** Толщина аккуратных границ — 1px везде. */
export const borderWidth = 1;

interface Shadow {
  shadowColor: string;
  shadowOpacity: number;
  shadowRadius: number;
  shadowOffset: { width: number; height: number };
  elevation: number;
}

/**
 * Тени-хелперы: минимум тени, только для поднятия поверхности.
 * На web они превращаются в box-shadow.
 */
export const shadows = {
  none: {
    shadowColor: 'transparent',
    shadowOpacity: 0,
    shadowRadius: 0,
    shadowOffset: { width: 0, height: 0 },
    elevation: 0,
  } satisfies Shadow,
  low: {
    shadowColor: '#000000',
    shadowOpacity: 0.06,
    shadowRadius: 8,
    shadowOffset: { width: 0, height: 2 },
    elevation: 1,
  } satisfies Shadow,
  high: {
    shadowColor: '#000000',
    shadowOpacity: 0.1,
    shadowRadius: 16,
    shadowOffset: { width: 0, height: 6 },
    elevation: 4,
  } satisfies Shadow,
} as const;

export type ShadowLevel = keyof typeof shadows;
