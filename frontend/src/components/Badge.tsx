import { Text, View } from "react-native";

export type BadgeTone = "alert" | "entry" | "primary" | "neutral";

const containerTone: Record<BadgeTone, string> = {
  alert: "bg-alert-soft dark:bg-alert-soft-dark",
  entry: "bg-entry-soft dark:bg-entry-soft-dark",
  primary: "bg-primary-soft dark:bg-primary-soft-dark",
  neutral: "bg-surface-muted dark:bg-surface-muted-dark",
};

const textTone: Record<BadgeTone, string> = {
  alert: "text-alert dark:text-alert-dark",
  entry: "text-entry dark:text-entry-dark",
  primary: "text-primary dark:text-primary-dark",
  neutral: "text-content-muted dark:text-content-muted-dark",
};

export interface BadgeProps {
  label: string;
  tone?: BadgeTone;
}

/** Badge de statut en pilule. */
export function Badge({ label, tone = "neutral" }: BadgeProps) {
  return (
    <View className={`self-start rounded-full px-3 py-1 ${containerTone[tone]}`}>
      <Text className={`font-inter-semibold text-xs ${textTone[tone]}`}>{label}</Text>
    </View>
  );
}
