import { CloudOff, RotateCw } from "lucide-react-native";
import { Text, View } from "react-native";

import { Button } from "./Button";
import { Icon } from "./Icon";

export interface ErrorStateProps {
  onRetry: () => void;
  /** Détail technique (message de l'API), affiché sous le titre. */
  message?: string;
}

/** Échec de chargement : message en alerte + bouton « Réessayer ». */
export function ErrorState({ onRetry, message }: ErrorStateProps) {
  return (
    <View className="items-center justify-center gap-3 px-8 py-16">
      <View className="mb-2 h-20 w-20 items-center justify-center rounded-full bg-alert-soft dark:bg-alert-soft-dark">
        <Icon icon={CloudOff} tone="alert" size={36} />
      </View>
      <Text
        accessibilityRole="alert"
        className="text-center font-inter-bold text-xl text-content dark:text-content-dark"
      >
        Impossible de charger les données
      </Text>
      {message ? (
        <Text className="text-center font-inter text-base text-content-muted dark:text-content-muted-dark">
          {message}
        </Text>
      ) : null}
      <Button label="Réessayer" icon={RotateCw} onPress={onRetry} className="mt-4 self-stretch" size="lg" />
    </View>
  );
}
