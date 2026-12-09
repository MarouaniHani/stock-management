import type { ReactNode } from "react";
import { View } from "react-native";

/** Fond d'écran commun (clair/sombre). */
export function ScreenContainer({ children }: { children: ReactNode }) {
  return <View className="flex-1 bg-background dark:bg-background-dark">{children}</View>;
}
