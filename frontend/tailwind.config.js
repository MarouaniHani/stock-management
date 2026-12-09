// Couleurs : échelles Tailwind regroupées dans src/theme/palette.js (aussi lue par les thèmes de navigation).
const colors = require("./src/theme/palette");

/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ["./app/**/*.{js,jsx,ts,tsx}", "./src/**/*.{js,jsx,ts,tsx}"],
  presets: [require("nativewind/preset")],
  // "media" : suit automatiquement le schéma clair/sombre du système
  // (useColorScheme sur iOS/Android, prefers-color-scheme sur le web).
  darkMode: "media",
  theme: {
    extend: {
      colors: {
        // Action principale
        primary: {
          ...colors.indigo,
          DEFAULT: colors.indigo[600],
          dark: colors.indigo[400],
          soft: colors.indigo[50],
          "soft-dark": colors.indigo[950],
        },
        // Succès / entrée de stock
        success: { ...colors.emerald, DEFAULT: colors.emerald[600], dark: colors.emerald[400] },
        entry: { DEFAULT: colors.emerald[600], dark: colors.emerald[400], soft: colors.emerald[50], "soft-dark": colors.emerald[950] },
        // Danger / sortie de stock / alerte de seuil
        danger: { ...colors.rose, DEFAULT: colors.rose[600], dark: colors.rose[400] },
        exit: { DEFAULT: colors.rose[600], dark: colors.rose[400], soft: colors.rose[50], "soft-dark": colors.rose[950] },
        alert: { DEFAULT: colors.rose[600], dark: colors.rose[400], soft: colors.rose[50], "soft-dark": colors.rose[950] },
        // Fonds et surfaces
        background: { DEFAULT: colors.slate[50], dark: colors.slate[950] },
        surface: {
          DEFAULT: colors.white,
          muted: colors.slate[100],
          dark: colors.slate[900],
          "muted-dark": colors.slate[800],
        },
        border: { DEFAULT: colors.slate[200], dark: colors.slate[800] },
        // Voile derrière les boîtes de dialogue
        overlay: { DEFAULT: "rgba(15, 23, 42, 0.45)", dark: "rgba(2, 6, 23, 0.7)" },
        // Textes
        content: {
          DEFAULT: colors.slate[900],
          muted: colors.slate[500],
          inverse: colors.white,
          dark: colors.slate[50],
          "muted-dark": colors.slate[400],
        },
      },
      fontFamily: {
        inter: ["Inter_400Regular"],
        "inter-medium": ["Inter_500Medium"],
        "inter-semibold": ["Inter_600SemiBold"],
        "inter-bold": ["Inter_700Bold"],
      },
      fontSize: {
        quantity: ["56px", { lineHeight: "64px" }],
        "quantity-sm": ["36px", { lineHeight: "44px" }],
      },
      boxShadow: {
        soft: "0 2px 8px rgba(15, 23, 42, 0.08)",
        "soft-lg": "0 8px 24px rgba(15, 23, 42, 0.12)",
      },
      width: { sheet: "32rem" },
      minHeight: { touch: "48px" },
      minWidth: { touch: "48px" },
      borderRadius: { card: "16px" },
    },
  },
  plugins: [],
};
