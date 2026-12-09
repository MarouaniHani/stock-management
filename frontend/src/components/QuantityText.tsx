import { Text } from "react-native";

export interface QuantityTextProps {
  value: number;
  size?: "lg" | "md";
  alert?: boolean;
}

/** Quantité en très grand (une seule valeur par <Text>). */
export function QuantityText({ value, size = "md", alert = false }: QuantityTextProps) {
  const sizeClass = size === "lg" ? "text-quantity" : "text-quantity-sm";
  const toneClass = alert ? "text-alert dark:text-alert-dark" : "text-content dark:text-content-dark";
  return <Text className={`font-inter-bold ${sizeClass} ${toneClass}`}>{value}</Text>;
}
