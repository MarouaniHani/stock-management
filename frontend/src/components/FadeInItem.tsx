import type { ReactNode } from "react";
import Animated, { FadeInDown } from "react-native-reanimated";

/** Apparition échelonnée d'un élément de liste (les 10 premiers décalés de 50 ms). */
export function FadeInItem({ index, children }: { index: number; children: ReactNode }) {
  return (
    <Animated.View entering={FadeInDown.delay(Math.min(index, 10) * 50).duration(320)}>{children}</Animated.View>
  );
}
