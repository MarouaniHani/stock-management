import type { LucideIcon } from "lucide-react-native";
import { Text, View } from "react-native";

import { Icon } from "./Icon";

export interface EmptyStateProps {
  icon: LucideIcon;
  title: string;
  description?: string;
}

/** État vide : icône dans une pastille + une phrase. */
export function EmptyState({ icon, title, description }: EmptyStateProps) {
  return (
    <View className="items-center justify-center gap-3 px-8 py-16">
      <View className="mb-2 h-20 w-20 items-center justify-center rounded-full bg-primary-soft dark:bg-primary-soft-dark">
        <Icon icon={icon} tone="primary" size={36} />
      </View>
      <Text className="text-center font-inter-bold text-xl text-content dark:text-content-dark">{title}</Text>
      {description ? (
        <Text className="text-center font-inter text-base text-content-muted dark:text-content-muted-dark">
          {description}
        </Text>
      ) : null}
    </View>
  );
}
