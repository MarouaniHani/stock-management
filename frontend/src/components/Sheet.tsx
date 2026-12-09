import type { ReactNode } from "react";
import { KeyboardAvoidingView, Modal, Platform, Pressable, ScrollView, Text, View } from "react-native";
import Animated, { FadeInDown } from "react-native-reanimated";

export interface SheetProps {
  visible: boolean;
  title: string;
  onClose: () => void;
  /** Requête en cours : ni le fond ni le bouton retour Android ne ferment la fenêtre. */
  busy?: boolean;
  children: ReactNode;
}

/** Fenêtre modale dans l'application (formulaires, confirmations), centrée sur web, en bas sur mobile. */
export function Sheet({ visible, title, onClose, busy = false, children }: SheetProps) {
  const close = () => {
    if (!busy) onClose();
  };
  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={close}>
      <KeyboardAvoidingView
        behavior={Platform.OS === "ios" ? "padding" : Platform.OS === "android" ? "height" : undefined}
        className="flex-1 justify-end bg-overlay dark:bg-overlay-dark web:items-center web:justify-center"
      >
        <Pressable
          accessibilityElementsHidden
          importantForAccessibility="no-hide-descendants"
          onPress={close}
          className="absolute inset-0"
        />
        <Animated.View entering={FadeInDown.duration(220)}>
          <View className="max-h-full rounded-t-3xl bg-surface shadow-soft-lg dark:bg-surface-dark web:w-sheet web:max-w-full web:rounded-3xl">
            <ScrollView keyboardShouldPersistTaps="handled" contentContainerClassName="gap-5 p-6 pb-10">
              <Text accessibilityRole="header" className="font-inter-bold text-2xl text-content dark:text-content-dark">
                {title}
              </Text>
              {children}
            </ScrollView>
          </View>
        </Animated.View>
      </KeyboardAvoidingView>
    </Modal>
  );
}
