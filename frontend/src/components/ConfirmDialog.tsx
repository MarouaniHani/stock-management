import { Text, View } from "react-native";

import { Button } from "./Button";
import { ErrorAlert } from "./ErrorAlert";
import { Sheet } from "./Sheet";

export interface ConfirmDialogProps {
  visible: boolean;
  title: string;
  message?: string;
  confirmLabel?: string;
  onConfirm: () => void;
  onCancel: () => void;
  loading?: boolean;
  /** Erreur de l'action confirmée (le dialogue reste ouvert). */
  error?: { title: string; message: string } | null;
}

/** Confirmation dans l'application (pas d'Alert.alert, qui ne fonctionne pas sur le web). */
export function ConfirmDialog({
  visible,
  title,
  message,
  confirmLabel = "Confirmer",
  onConfirm,
  onCancel,
  loading = false,
  error,
}: ConfirmDialogProps) {
  return (
    <Sheet visible={visible} title={title} onClose={onCancel}>
      {message ? (
        <Text className="font-inter text-base text-content-muted dark:text-content-muted-dark">{message}</Text>
      ) : null}
      {error ? <ErrorAlert title={error.title} message={error.message} /> : null}
      <View className="flex-row gap-3">
        <Button label="Annuler" variant="secondary" onPress={onCancel} className="flex-1" size="lg" />
        <Button label={confirmLabel} variant="danger" onPress={onConfirm} loading={loading} className="flex-1" size="lg" />
      </View>
    </Sheet>
  );
}
