/**
 * Below are the colors that are used in the app. The colors are defined in the light and dark mode.
 * There are many other ways to style your app. For example, [Nativewind](https://www.nativewind.dev/), [Tamagui](https://tamagui.dev/), [unistyles](https://unistyl.es/), etc.
 */

import '@/global.css';

import { Platform } from 'react-native';

// Native counterparts to the tokens in static/css/core/variables.css.
export const BandPlanColors = {
  primary: '#C92A2A',
  primaryLink: '#EF4444',
  primaryHover: '#E03535',
  primaryDark: '#A52020',
  primaryMuted: '#ba23221a',

  secondary: '#3F6FAF',
  secondaryHover: '#4B7FC4',
  secondaryDark: '#31578A',
  secondaryLight: '#4A8BE8',

  tertiary: '#2F8F83',
  tertiaryHover: '#3AA396',
  tertiaryDark: '#246F66',
  tertiaryLight: '#35B7A5',

  backgroundPage: '#101113',
  backgroundPanel: '#17191C',
  backgroundCard: '#222428',
  backgroundInput: '#292D31',
  backgroundLight: '#6F747A',

  border: '#34383D',
  borderLight: '#454A50',

  textPrimary: '#fcfcfc',
  textSecondary: '#cecece',
  textMuted: '#a2a7ac',
  textUserTag: '#ffffff',

  success: '#2FA84F',
  warning: '#E39A18',
  danger: '#D64040',
} as const;

export const Colors = {
  light: {
    text: '#000000',
    background: '#ffffff',
    backgroundElement: '#F0F0F3',
    backgroundSelected: '#E0E1E6',
    textSecondary: '#60646C',
  },
  dark: {
    text: '#ffffff',
    background: '#000000',
    backgroundElement: '#212225',
    backgroundSelected: '#2E3135',
    textSecondary: '#B0B4BA',
  },
} as const;

export type ThemeColor = keyof typeof Colors.light & keyof typeof Colors.dark;

export const Fonts = Platform.select({
  ios: {
    /** iOS `UIFontDescriptorSystemDesignDefault` */
    sans: 'system-ui',
    /** iOS `UIFontDescriptorSystemDesignSerif` */
    serif: 'ui-serif',
    /** iOS `UIFontDescriptorSystemDesignRounded` */
    rounded: 'ui-rounded',
    /** iOS `UIFontDescriptorSystemDesignMonospaced` */
    mono: 'ui-monospace',
  },
  default: {
    sans: 'normal',
    serif: 'serif',
    rounded: 'normal',
    mono: 'monospace',
  },
  web: {
    sans: 'var(--font-display)',
    serif: 'var(--font-serif)',
    rounded: 'var(--font-rounded)',
    mono: 'var(--font-mono)',
  },
});

export const Spacing = {
  half: 2,
  one: 4,
  two: 8,
  three: 16,
  four: 24,
  five: 32,
  six: 64,
} as const;

export const BottomTabInset = Platform.select({ ios: 50, android: 80 }) ?? 0;
export const MaxContentWidth = 800;
