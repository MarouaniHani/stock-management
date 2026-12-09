import type { ReactNode } from "react";
import { Text, View } from "react-native";

export interface ListHeaderProps {
  title: string;
  subtitle?: string;
  action?: ReactNode;
}

/** En-tête de liste : titre en gras, résumé, action éventuelle. */
export function ListHeader({ title, subtitle, action }: ListHeaderProps) {
  return (
    <View className="mb-2 gap-4">
      <View className="gap-1">
        <Text accessibilityRole="header" className="font-inter-bold text-3xl text-content dark:text-content-dark">
          {title}
        </Text>
        {subtitle ? (
          <Text className="font-inter text-base text-content-muted dark:text-content-muted-dark">{subtitle}</Text>
        ) : null}
      </View>
      {action}
    </View>
  );
}
