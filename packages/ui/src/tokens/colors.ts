/**
 * Цветовые токены PARALLEL.
 * Монохромная основа (белый / графитовый / чёрный) + один акцентный зелёный.
 */

/** Единый акцентный зелёный — зафиксирован для всех тем. */
export const ACCENT = '#00C566';

export interface ThemeColors {
  /** Фон экрана */
  background: string;
  /** Поверхность: карточки, шапки */
  surface: string;
  /** Вторичная поверхность: инпуты, чипы, скелетоны */
  surfaceAlt: string;
  /** Утопленная поверхность: таб-бар, подложки */
  surfaceSunken: string;
  /** Границы 1px */
  border: string;
  /** Акцентная граница (фокус, активный элемент) */
  borderStrong: string;
  /** Основной текст */
  text: string;
  /** Вторичный текст */
  textSecondary: string;
  /** Третичный текст: подписи, плейсхолдеры */
  textTertiary: string;
  /** Текст на акцентной заливке */
  textOnAccent: string;
  /** Акцентный зелёный */
  accent: string;
  /** Акцент при нажатии */
  accentPressed: string;
  /** Мягкая заливка акцента (бейджи, подсветка) */
  accentSoft: string;
  danger: string;
  dangerSoft: string;
  warning: string;
  warningSoft: string;
  /** Скелетоны */
  skeleton: string;
  /** Затемнение под модалками */
  overlay: string;
}

export const lightColors: ThemeColors = {
  background: '#FFFFFF',
  surface: '#FFFFFF',
  surfaceAlt: '#F4F4F6',
  surfaceSunken: '#EDEDF1',
  border: '#E3E3E8',
  borderStrong: '#B9B9C1',
  text: '#0A0A0B',
  textSecondary: '#61616A',
  textTertiary: '#96969E',
  textOnAccent: '#052117',
  accent: ACCENT,
  accentPressed: '#00A857',
  accentSoft: '#E4F9EE',
  danger: '#E5484D',
  dangerSoft: '#FDECEC',
  warning: '#B4740B',
  warningSoft: '#FCF2DF',
  skeleton: '#ECECF0',
  overlay: 'rgba(10, 10, 11, 0.45)',
};

export const darkColors: ThemeColors = {
  background: '#0A0A0B',
  surface: '#141416',
  surfaceAlt: '#1C1C20',
  surfaceSunken: '#101012',
  border: '#26262B',
  borderStrong: '#3D3D44',
  text: '#F7F7F8',
  textSecondary: '#A2A2AB',
  textTertiary: '#74747D',
  textOnAccent: '#052117',
  accent: ACCENT,
  accentPressed: '#19D97A',
  accentSoft: 'rgba(0, 197, 102, 0.16)',
  danger: '#FF6369',
  dangerSoft: 'rgba(255, 99, 105, 0.16)',
  warning: '#F5A524',
  warningSoft: 'rgba(245, 165, 36, 0.16)',
  skeleton: '#232327',
  overlay: 'rgba(0, 0, 0, 0.6)',
};
