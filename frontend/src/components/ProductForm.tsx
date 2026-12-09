import { useState } from "react";
import { View } from "react-native";

import type { Product } from "../api/types";
import { Button } from "./Button";
import { ErrorAlert } from "./ErrorAlert";
import { TextField } from "./TextField";

export interface ProductFormValues {
  sku: string;
  name: string;
  unit: string;
  minThreshold: number;
}

export interface ProductFormProps {
  /** Produit modifié ; absent = création. Le SKU n'est pas modifiable. */
  product?: Product;
  onSubmit: (values: ProductFormValues) => void;
  onCancel: () => void;
  submitting?: boolean;
  /** Erreur renvoyée par l'API (le formulaire reste ouvert). */
  apiError?: string | null;
}

type Field = "sku" | "name" | "unit" | "minThreshold";
type Errors = Partial<Record<Field, string>>;

const REQUIRED = "Champ obligatoire";
const MAX_THRESHOLD = 2147483647;

function validate(values: Record<Field, string>, checkSku: boolean): Errors {
  const errors: Errors = {};
  if (checkSku && values.sku.trim() === "") errors.sku = REQUIRED;
  if (values.name.trim() === "") errors.name = REQUIRED;
  if (values.unit.trim() === "") errors.unit = REQUIRED;
  const threshold = values.minThreshold.trim();
  if (threshold !== "" && (!/^\d+$/.test(threshold) || Number(threshold) > MAX_THRESHOLD)) {
    errors.minThreshold = "Seuil invalide (entier positif ou nul)";
  }
  return errors;
}

/** Formulaire de création / modification d'un produit. */
export function ProductForm({ product, onSubmit, onCancel, submitting = false, apiError }: ProductFormProps) {
  const editing = product !== undefined;
  const [values, setValues] = useState<Record<Field, string>>({
    sku: product?.sku ?? "",
    name: product?.name ?? "",
    unit: product?.unit ?? "",
    minThreshold: product ? String(product.minThreshold) : "",
  });
  const [errors, setErrors] = useState<Errors>({});

  const set = (field: Field) => (text: string) => {
    setValues((v) => ({ ...v, [field]: text }));
    if (errors[field]) setErrors((e) => ({ ...e, [field]: undefined }));
  };

  const submit = () => {
    if (submitting) return;
    const found = validate(values, !editing);
    setErrors(found);
    if (Object.values(found).some(Boolean)) return;
    const threshold = values.minThreshold.trim();
    onSubmit({
      sku: values.sku.trim(),
      name: values.name.trim(),
      unit: values.unit.trim(),
      minThreshold: threshold === "" ? 0 : Number(threshold),
    });
  };

  return (
    <View className="gap-5">
      <TextField
        label="SKU"
        value={values.sku}
        onChangeText={set("sku")}
        editable={!editing}
        autoCapitalize="characters"
        placeholder="ex. CAB-001"
        error={errors.sku}
        hint={editing ? "Le SKU ne peut pas être modifié." : undefined}
      />
      <TextField label="Nom" value={values.name} onChangeText={set("name")} placeholder="ex. Câble RJ45" error={errors.name} />
      <TextField
        label="Unité"
        value={values.unit}
        onChangeText={set("unit")}
        autoCapitalize="none"
        placeholder="ex. pièce, boîte, carton"
        error={errors.unit}
      />
      <TextField
        label="Seuil d'alerte"
        value={values.minThreshold}
        onChangeText={set("minThreshold")}
        keyboardType="number-pad"
        placeholder="0"
        error={errors.minThreshold}
        hint="Alerte quand le stock descend à ce niveau (0 = pas d'alerte)."
      />
      {apiError ? <ErrorAlert title="Enregistrement impossible" message={apiError} /> : null}
      <View className="flex-row gap-3">
        <Button label="Annuler" variant="secondary" onPress={onCancel} disabled={submitting} className="flex-1" size="lg" />
        <Button label="Enregistrer" onPress={submit} loading={submitting} className="flex-1" size="lg" />
      </View>
    </View>
  );
}
