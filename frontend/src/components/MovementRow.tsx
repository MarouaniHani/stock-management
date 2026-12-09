import { ArrowDownLeft, ArrowUpRight } from "lucide-react-native";
import { Text, View } from "react-native";

import type { Movement } from "../api/types";
import { cardClassName } from "./Card";
import { Icon } from "./Icon";

function formatDate(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  return date.toLocaleString("fr-FR", {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

/** Ligne d'historique : « +N unité » (entrée, émeraude) ou « -N unité » (sortie, rose). */
export function MovementRow({ movement, unit }: { movement: Movement; unit: string }) {
  const isEntry = movement.type === "in";
  return (
    <View className={`${cardClassName} flex-row items-center gap-4`}>
      <View
        className={`h-12 w-12 items-center justify-center rounded-full ${
          isEntry ? "bg-entry-soft dark:bg-entry-soft-dark" : "bg-exit-soft dark:bg-exit-soft-dark"
        }`}
      >
        <Icon icon={isEntry ? ArrowDownLeft : ArrowUpRight} tone={isEntry ? "entry" : "exit"} size={22} />
      </View>
      <View className="flex-1 gap-1">
        <Text
          className={`font-inter-bold text-xl ${
            isEntry ? "text-entry dark:text-entry-dark" : "text-exit dark:text-exit-dark"
          }`}
        >
          {`${isEntry ? "+" : "-"}${movement.quantity} ${unit}`}
        </Text>
        <Text className="font-inter text-sm text-content-muted dark:text-content-muted-dark">
          {`${isEntry ? "Entrée" : "Sortie"} · ${formatDate(movement.date)}`}
        </Text>
        {movement.comment ? (
          <Text className="font-inter text-base text-content dark:text-content-dark">{movement.comment}</Text>
        ) : null}
      </View>
    </View>
  );
}
