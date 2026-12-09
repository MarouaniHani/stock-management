import { Text, TextInput, View, type TextInputProps } from "react-native";

import { useThemeColors } from "../theme/colors";

export interface TextFieldProps
  extends Pick<
    TextInputProps,
    "value" | "onChangeText" | "keyboardType" | "editable" | "autoCapitalize" | "placeholder" | "multiline" | "autoFocus"
  > {
  label: string;
  /** Message d'erreur de validation, affiché sous le champ. */
  error?: string;
  hint?: string;
}

/** Champ de saisie avec libellé (aussi utilisé comme nom accessible) et message d'erreur. */
export function TextField({ label, error, hint, editable = true, multiline, ...inputProps }: TextFieldProps) {
  const colors = useThemeColors();
  const stateClass = error
    ? "bg-alert-soft dark:bg-alert-soft-dark"
    : editable
      ? "bg-surface-muted dark:bg-surface-muted-dark"
      : "bg-surface-muted opacity-60 dark:bg-surface-muted-dark";
  return (
    <View className="gap-2">
      <Text className="font-inter-semibold text-sm text-content-muted dark:text-content-muted-dark">{label}</Text>
      <TextInput
        {...inputProps}
        accessibilityLabel={label}
        editable={editable}
        multiline={multiline}
        placeholderTextColor={colors.placeholder}
        className={`${multiline ? "min-h-24" : "min-h-touch"} rounded-xl px-4 py-3 font-inter text-lg text-content dark:text-content-dark ${stateClass}`}
      />
      {error ? (
        <Text className="font-inter-medium text-sm text-alert dark:text-alert-dark">{error}</Text>
      ) : hint ? (
        <Text className="font-inter text-sm text-content-muted dark:text-content-muted-dark">{hint}</Text>
      ) : null}
    </View>
  );
}
