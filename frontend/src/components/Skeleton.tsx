import { useEffect } from "react";
import { View } from "react-native";
import Animated, {
  cancelAnimation,
  useAnimatedStyle,
  useSharedValue,
  withRepeat,
  withTiming,
} from "react-native-reanimated";

import { cardClassName } from "./Card";

export interface SkeletonProps {
  className?: string;
}

/** Bloc gris qui « respire » en attendant les données. */
export function Skeleton({ className = "" }: SkeletonProps) {
  const opacity = useSharedValue(1);
  useEffect(() => {
    opacity.set(withRepeat(withTiming(0.45, { duration: 800 }), -1, true));
    return () => cancelAnimation(opacity);
  }, [opacity]);
  const animatedStyle = useAnimatedStyle(() => ({ opacity: opacity.get() }));

  return (
    <Animated.View style={animatedStyle}>
      <View className={`rounded-lg bg-surface-muted dark:bg-surface-muted-dark ${className}`} />
    </Animated.View>
  );
}

export interface SkeletonListProps {
  /** Nombre de cartes fantômes. */
  count?: number;
}

/** Squelettes d'une liste de cartes ; seul élément affiché pendant le chargement. */
export function SkeletonList({ count = 4 }: SkeletonListProps) {
  return (
    <View accessible accessibilityLabel="Chargement" accessibilityRole="progressbar" className="gap-4 p-5">
      {Array.from({ length: count }, (_, i) => (
        <View key={i} className={`${cardClassName} gap-3`}>
          <View className="flex-row items-center justify-between">
            <View className="gap-2">
              <Skeleton className="h-3 w-20" />
              <Skeleton className="h-5 w-44" />
            </View>
            <Skeleton className="h-10 w-14 rounded-xl" />
          </View>
          <Skeleton className="h-3 w-28" />
        </View>
      ))}
    </View>
  );
}

/** Squelette de la fiche produit (en-tête + historique). */
export function SkeletonDetail() {
  return (
    <View accessible accessibilityLabel="Chargement" accessibilityRole="progressbar" className="gap-4 p-5">
      <View className={`${cardClassName} gap-4`}>
        <Skeleton className="h-3 w-24" />
        <Skeleton className="h-7 w-56" />
        <Skeleton className="h-16 w-32 rounded-xl" />
      </View>
      <View className="flex-row gap-3">
        <View className="flex-1">
          <Skeleton className="h-14 rounded-2xl" />
        </View>
        <View className="flex-1">
          <Skeleton className="h-14 rounded-2xl" />
        </View>
      </View>
      {[0, 1, 2].map((i) => (
        <View key={i} className={`${cardClassName} gap-2`}>
          <Skeleton className="h-5 w-24" />
          <Skeleton className="h-3 w-40" />
        </View>
      ))}
    </View>
  );
}
