import { CircleAlert } from "lucide-react-native";
import { Text, View } from "react-native";

import { Icon } from "./Icon";

export interface ErrorAlertProps {
  title: string;
  message: string;
}

/** Bandeau d'erreur d'une action (message de l'API), annoncé comme alerte. */
export function ErrorAlert({ title, message }: ErrorAlertProps) {
  return (
    <View
      accessible
      accessibilityRole="alert"
      className="flex-row gap-3 rounded-2xl bg-alert-soft p-4 dark:bg-alert-soft-dark"
    >
      <Icon icon={CircleAlert} tone="alert" size={22} />
      <View className="flex-1 gap-1">
        <Text className="font-inter-bold text-base text-alert dark:text-alert-dark">{title}</Text>
        <Text className="font-inter text-base text-content dark:text-content-dark">{message}</Text>
      </View>
    </View>
  );
}
