import type { LucideIcon } from "lucide-react-native";

import { useThemeColors, type ColorTone } from "../theme/colors";

export interface IconProps {
  icon: LucideIcon;
  /** Couleur sémantique (suit le mode clair/sombre). */
  tone?: ColorTone;
  size?: number;
  strokeWidth?: number;
}

/** Icône lucide colorée avec les tokens du thème (les SVG n'acceptent pas de classes NativeWind). */
export function Icon({ icon: LucideComponent, tone = "content", size = 20, strokeWidth = 2 }: IconProps) {
  const colors = useThemeColors();
  return <LucideComponent color={colors[tone]} size={size} strokeWidth={strokeWidth} />;
}
