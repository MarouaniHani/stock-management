import type { ReactNode } from "react";
import { Pressable, View, type GestureResponderEvent, type PressableProps } from "react-native";
import Animated, { useAnimatedStyle, useSharedValue, withSpring } from "react-native-reanimated";

export interface AnimatedPressableProps extends Omit<PressableProps, "children" | "style"> {
  children: ReactNode;
  /** Classes de placement de la zone touchable (flex-1, self-start…). */
  className?: string;
  /** Classes de l'apparence (fond, arrondi, marges internes…), qui suit l'animation. */
  contentClassName?: string;
  /** Échelle au moment de l'appui (0.97 par défaut). */
  pressedScale?: number;
}

const SPRING = { damping: 18, stiffness: 320, mass: 0.6 };

/**
 * Pressable avec un léger effet de pression (scale) animé par Reanimated.
 * L'animation porte sur une vue intermédiaire : les classes NativeWind restent sur des vues standard.
 */
export function AnimatedPressable({
  children,
  className,
  contentClassName,
  pressedScale = 0.97,
  onPressIn,
  onPressOut,
  disabled,
  ...rest
}: AnimatedPressableProps) {
  const scale = useSharedValue(1);
  const animatedStyle = useAnimatedStyle(() => ({ transform: [{ scale: scale.get() }] }));

  const handlePressIn = (event: GestureResponderEvent) => {
    scale.set(withSpring(pressedScale, SPRING));
    onPressIn?.(event);
  };
  const handlePressOut = (event: GestureResponderEvent) => {
    scale.set(withSpring(1, SPRING));
    onPressOut?.(event);
  };

  return (
    <Pressable
      {...rest}
      disabled={disabled}
      onPressIn={handlePressIn}
      onPressOut={handlePressOut}
      className={className}
    >
      <Animated.View style={animatedStyle}>
        <View className={contentClassName}>{children}</View>
      </Animated.View>
    </Pressable>
  );
}
