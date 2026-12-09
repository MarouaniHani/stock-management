/**
 * Thèmes clair/sombre d'Expo Router (en-têtes, barre d'onglets) construits sur la palette.
 */
import { DarkTheme, DefaultTheme, type Theme } from "expo-router";

import { themeColors } from "./colors";

const fonts: Theme["fonts"] = {
  regular: { fontFamily: "Inter_400Regular", fontWeight: "400" },
  medium: { fontFamily: "Inter_500Medium", fontWeight: "500" },
  bold: { fontFamily: "Inter_700Bold", fontWeight: "700" },
  heavy: { fontFamily: "Inter_700Bold", fontWeight: "700" },
};

function build(base: Theme, scheme: "light" | "dark"): Theme {
  const c = themeColors[scheme];
  return {
    ...base,
    colors: {
      ...base.colors,
      primary: c.primary,
      background: c.background,
      card: c.surface,
      text: c.content,
      border: c.border,
      notification: c.alert,
    },
    fonts,
  };
}

export const lightNavigationTheme = build(DefaultTheme, "light");
export const darkNavigationTheme = build(DarkTheme, "dark");
