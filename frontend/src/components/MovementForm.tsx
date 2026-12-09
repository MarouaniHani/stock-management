import { useState } from "react";
import { View } from "react-native";

import type { MovementType } from "../api/types";
import { Button } from "./Button";
import { ErrorAlert } from "./ErrorAlert";
import { TextField } from "./TextField";

export interface MovementFormValues {
  quantity: number;
  /** Absent si le commentaire est vide. */
  comment?: string;
}

export interface MovementFormProps {
  type: MovementType;
  unit: string;
  onSubmit: (values: MovementFormValues) => void;
  onCancel: () => void;
  submitting?: boolean;
  apiError?: { title: string; message: string } | null;
  /** Appelé quand la quantité change (pour effacer l'erreur de l'API). */
  onQuantityChange?: () => void;
}

const MAX_QUANTITY = 1000000000;

/** Saisie d'une entrée ou d'une sortie de stock. */
export function MovementForm({ type, unit, onSubmit, onCancel, submitting = false, apiError, onQuantityChange }: MovementFormProps) {
  const [quantity, setQuantity] = useState("");
  const [comment, setComment] = useState("");
  const [quantityError, setQuantityError] = useState<string | undefined>();

  const submit = () => {
    if (submitting) return;
    const raw = quantity.trim();
    const value = Number(raw);
    if (!/^\d+$/.test(raw) || value < 1 || value > MAX_QUANTITY) {
      setQuantityError("Quantité invalide");
      return;
    }
    setQuantityError(undefined);
    const trimmed = comment.trim();
    onSubmit(trimmed === "" ? { quantity: value } : { quantity: value, comment: trimmed });
  };

  return (
    <View className="gap-5">
      <TextField
        label="Quantité"
        value={quantity}
        onChangeText={(text) => {
          setQuantity(text);
          if (quantityError) setQuantityError(undefined);
          onQuantityChange?.();
        }}
        keyboardType="number-pad"
        placeholder={`Nombre (${unit})`}
        error={quantityError}
        autoFocus
      />
      <TextField
        label="Commentaire"
        value={comment}
        onChangeText={setComment}
        placeholder={type === "in" ? "ex. Réception fournisseur" : "ex. Commande 42"}
        multiline
      />
      {apiError ? <ErrorAlert title={apiError.title} message={apiError.message} /> : null}
      <View className="flex-row gap-3">
        <Button label="Annuler" variant="secondary" onPress={onCancel} disabled={submitting} className="flex-1" size="lg" />
        <Button
          label="Valider"
          variant={type === "in" ? "entry" : "exit"}
          onPress={submit}
          loading={submitting}
          className="flex-1"
          size="lg"
        />
      </View>
    </View>
  );
}
