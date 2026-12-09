import type { ReactNode } from "react";
import { View } from "react-native";

export interface CardProps {
  children: ReactNode;
  className?: string;
}

export const cardClassName = "rounded-2xl bg-surface p-5 shadow-soft dark:bg-surface-dark dark:shadow-none";

/** Carte de contenu : coins arrondis, ombre très douce, pas de bordure. */
export function Card({ children, className = "" }: CardProps) {
  return <View className={`${cardClassName} ${className}`}>{children}</View>;
}
