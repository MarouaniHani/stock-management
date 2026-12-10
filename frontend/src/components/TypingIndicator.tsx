import { ActivityIndicator, Text, View } from "react-native";

import { useThemeColors } from "../theme/colors";

export interface TypingIndicatorProps {
  label?: string;
}

/** Indicateur « l'assistant réfléchit » affiché pendant la requête. */
export function TypingIndicator({ label = "L'assistant réfléchit…" }: TypingIndicatorProps) {
  const colors = useThemeColors();
  return (
    <View
      accessibilityRole="progressbar"
      accessibilityLiveRegion="polite"
      className="flex-row items-center gap-3 self-start rounded-2xl rounded-bl-md bg-surface px-4 py-3 shadow-soft dark:bg-surface-dark dark:shadow-none"
    >
      <ActivityIndicator size="small" color={colors.primary} />
      <Text className="font-inter-medium text-base text-content-muted dark:text-content-muted-dark">{label}</Text>
    </View>
  );
}
