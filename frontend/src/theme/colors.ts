/**
 * Couleurs résolues pour les API qui n'acceptent pas de classes NativeWind
 * (icônes SVG, placeholderTextColor, RefreshControl, thèmes de navigation).
 * Toutes viennent de la palette partagée avec tailwind.config.js.
 */
import { useColorScheme } from "react-native";

import palette from "./palette";

export interface ThemeColors {
  primary: string;
  entry: string;
  exit: string;
  alert: string;
  background: string;
  surface: string;
  border: string;
  content: string;
  muted: string;
  inverse: string;
  placeholder: string;
}

export const themeColors: Record<"light" | "dark", ThemeColors> = {
  light: {
    primary: palette.indigo[600],
    entry: palette.emerald[600],
    exit: palette.rose[600],
    alert: palette.rose[600],
    background: palette.slate[50],
    surface: palette.white,
    border: palette.slate[200],
    content: palette.slate[900],
    muted: palette.slate[500],
    inverse: palette.white,
    placeholder: palette.slate[400],
  },
  dark: {
    primary: palette.indigo[400],
    entry: palette.emerald[400],
    exit: palette.rose[400],
    alert: palette.rose[400],
    background: palette.slate[950],
    surface: palette.slate[900],
    border: palette.slate[800],
    content: palette.slate[50],
    muted: palette.slate[400],
    inverse: palette.slate[950],
    placeholder: palette.slate[500],
  },
};

export type ColorTone = keyof ThemeColors;

/** Couleurs du schéma clair/sombre courant (suit le système, comme `darkMode: "media"`). */
export function useThemeColors(): ThemeColors {
  return useColorScheme() === "dark" ? themeColors.dark : themeColors.light;
}
