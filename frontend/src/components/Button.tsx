import type { LucideIcon } from "lucide-react-native";
import { Text, View } from "react-native";

import type { ColorTone } from "../theme/colors";
import { AnimatedPressable } from "./AnimatedPressable";
import { Icon } from "./Icon";

export type ButtonVariant = "primary" | "secondary" | "entry" | "exit" | "danger" | "ghost";

const containerVariant: Record<ButtonVariant, string> = {
  primary: "bg-primary dark:bg-primary-dark",
  secondary: "bg-surface-muted dark:bg-surface-muted-dark",
  entry: "bg-entry dark:bg-entry-dark",
  exit: "bg-exit dark:bg-exit-dark",
  danger: "bg-danger dark:bg-danger-dark",
  ghost: "bg-transparent",
};

const textVariant: Record<ButtonVariant, string> = {
  primary: "text-content-inverse dark:text-background-dark",
  secondary: "text-content dark:text-content-dark",
  entry: "text-content-inverse dark:text-background-dark",
  exit: "text-content-inverse dark:text-background-dark",
  danger: "text-content-inverse dark:text-background-dark",
  ghost: "text-primary dark:text-primary-dark",
};

const iconTone: Record<ButtonVariant, ColorTone> = {
  primary: "inverse",
  secondary: "content",
  entry: "inverse",
  exit: "inverse",
  danger: "inverse",
  ghost: "primary",
};

export interface ButtonProps {
  label: string;
  onPress: () => void;
  variant?: ButtonVariant;
  icon?: LucideIcon;
  /** Opération en cours : le bouton est désactivé et estompé. */
  loading?: boolean;
  disabled?: boolean;
  size?: "md" | "lg";
  /** Placement (flex-1, self-start…). */
  className?: string;
}

/** Bouton d'action : grand (48 px minimum), lisible, avec effet de pression. */
export function Button({
  label,
  onPress,
  variant = "primary",
  icon,
  loading = false,
  disabled = false,
  size = "md",
  className,
}: ButtonProps) {
  const inactive = disabled || loading;
  const sizeClass = size === "lg" ? "min-h-14 px-6" : "min-h-touch px-5";
  return (
    <AnimatedPressable
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ disabled: inactive, busy: loading }}
      disabled={inactive}
      onPress={onPress}
      className={className}
      contentClassName={`flex-row items-center justify-center gap-2 rounded-2xl py-3 ${sizeClass} ${containerVariant[variant]} ${
        inactive ? "opacity-60" : ""
      }`}
    >
      {icon ? (
        <View>
          <Icon icon={icon} tone={iconTone[variant]} size={size === "lg" ? 22 : 20} />
        </View>
      ) : null}
      <Text className={`font-inter-semibold ${size === "lg" ? "text-lg" : "text-base"} ${textVariant[variant]}`}>
        {label}
      </Text>
    </AnimatedPressable>
  );
}

export interface IconButtonProps {
  icon: LucideIcon;
  /** Nom accessible (obligatoire : le bouton n'a pas de texte visible). */
  label: string;
  onPress: () => void;
  tone?: "primary" | "danger" | "neutral";
}

const iconButtonContainer: Record<NonNullable<IconButtonProps["tone"]>, string> = {
  primary: "bg-primary-soft dark:bg-primary-soft-dark",
  danger: "bg-alert-soft dark:bg-alert-soft-dark",
  neutral: "bg-surface-muted dark:bg-surface-muted-dark",
};

const iconButtonTone: Record<NonNullable<IconButtonProps["tone"]>, ColorTone> = {
  primary: "primary",
  danger: "alert",
  neutral: "content",
};

/** Bouton rond à icône seule (48 px). */
export function IconButton({ icon, label, onPress, tone = "neutral" }: IconButtonProps) {
  return (
    <AnimatedPressable
      accessibilityRole="button"
      accessibilityLabel={label}
      onPress={onPress}
      pressedScale={0.9}
      hitSlop={4}
      contentClassName={`min-h-touch min-w-touch items-center justify-center rounded-full ${iconButtonContainer[tone]}`}
    >
      <Icon icon={icon} tone={iconButtonTone[tone]} size={20} />
    </AnimatedPressable>
  );
}
