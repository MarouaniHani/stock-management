import { ChevronRight } from "lucide-react-native";
import { Text, View } from "react-native";

import type { StockLevel } from "../api/types";
import { AnimatedPressable } from "./AnimatedPressable";
import { Badge } from "./Badge";
import { cardClassName } from "./Card";
import { Icon } from "./Icon";
import { QuantityText } from "./QuantityText";

export interface StockRowProps {
  item: StockLevel;
  onPress: () => void;
  /** Affiche « Seuil : N » même si le seuil est nul. */
  showThreshold?: boolean;
}

/** Ligne de stock (carte touchable) : SKU, nom, badge, quantité et unité. */
export function StockRow({ item, onPress, showThreshold = false }: StockRowProps) {
  return (
    <AnimatedPressable
      accessibilityRole="button"
      accessibilityLabel={`Ouvrir ${item.name}`}
      onPress={onPress}
      contentClassName={`${cardClassName} flex-row items-center gap-4`}
    >
      <View className="flex-1 gap-1.5">
        <Text className="font-inter-medium text-xs uppercase tracking-wider text-content-muted dark:text-content-muted-dark">
          {item.sku}
        </Text>
        <Text className="font-inter-bold text-lg text-content dark:text-content-dark">{item.name}</Text>
        <View className="mt-1 flex-row flex-wrap items-center gap-2">
          {item.belowThreshold ? <Badge label="Sous le seuil" tone="alert" /> : null}
          {showThreshold || item.minThreshold > 0 ? (
            <Text className="font-inter text-sm text-content-muted dark:text-content-muted-dark">
              {`Seuil : ${item.minThreshold}`}
            </Text>
          ) : null}
        </View>
      </View>
      <View className="items-end">
        <QuantityText value={item.quantity} alert={item.belowThreshold} />
        <Text className="font-inter-medium text-sm text-content-muted dark:text-content-muted-dark">{item.unit}</Text>
      </View>
      <Icon icon={ChevronRight} tone="muted" size={20} />
    </AnimatedPressable>
  );
}
