import { ArrowDownLeft, ArrowUpRight, History, SearchX } from "lucide-react-native";
import { useState } from "react";
import { FlatList, Text, View } from "react-native";

import { ApiError } from "../api/client";
import { errorMessage, isNotFound } from "../api/errors";
import { useCreateMovement, useMovements } from "../api/movements";
import { useProduct } from "../api/products";
import { useStock } from "../api/stock";
import type { MovementType, Product, StockLevel } from "../api/types";
import {
  Badge,
  Button,
  Card,
  EmptyState,
  ErrorState,
  FadeInItem,
  MovementForm,
  type MovementFormValues,
  MovementRow,
  QuantityText,
  ScreenContainer,
  Sheet,
  SkeletonDetail,
} from "../components";

export interface ProductDetailScreenProps {
  productId: number;
}

function movementError(error: unknown): { title: string; message: string } {
  if (error instanceof ApiError && error.status === 409) {
    return { title: "Stock insuffisant", message: error.message };
  }
  return { title: "Enregistrement impossible", message: errorMessage(error) };
}

interface HeaderProps {
  product: Product;
  level: StockLevel | undefined;
  quantity: number;
  onMovement: (type: MovementType) => void;
  hasMovements: boolean;
}

function ProductHeader({ product, level, quantity, onMovement, hasMovements }: HeaderProps) {
  const below = level?.belowThreshold ?? false;
  return (
    <View className="mb-2 gap-5">
      <Card className="gap-4">
        <View className="gap-1">
          <Text className="font-inter-medium text-sm uppercase tracking-wider text-content-muted dark:text-content-muted-dark">
            {product.sku}
          </Text>
          <Text accessibilityRole="header" className="font-inter-bold text-3xl text-content dark:text-content-dark">
            {product.name}
          </Text>
        </View>
        <View className="flex-row items-end gap-3">
          <QuantityText value={quantity} size="lg" alert={below} />
          <Text className="mb-2 font-inter-medium text-lg text-content-muted dark:text-content-muted-dark">
            {product.unit}
          </Text>
        </View>
        <View className="flex-row flex-wrap items-center gap-3">
          {below ? <Badge label="Sous le seuil" tone="alert" /> : null}
          <Text className="font-inter text-sm text-content-muted dark:text-content-muted-dark">
            {product.minThreshold > 0 ? `Seuil : ${product.minThreshold}` : "Pas de seuil d'alerte"}
          </Text>
        </View>
      </Card>
      <View className="flex-row gap-3">
        <Button label="Entrée" icon={ArrowDownLeft} variant="entry" size="lg" onPress={() => onMovement("in")} className="flex-1" />
        <Button label="Sortie" icon={ArrowUpRight} variant="exit" size="lg" onPress={() => onMovement("out")} className="flex-1" />
      </View>
      {hasMovements ? (
        <Text accessibilityRole="header" className="mt-2 font-inter-bold text-xl text-content dark:text-content-dark">
          Historique
        </Text>
      ) : null}
    </View>
  );
}

/** Fiche produit : stock actuel, entrées / sorties et historique des mouvements. */
export default function ProductDetailScreen({ productId }: ProductDetailScreenProps) {
  const productQuery = useProduct(productId);
  const stockQuery = useStock();
  const movementsQuery = useMovements(productId);
  const createMovement = useCreateMovement();
  const [formType, setFormType] = useState<MovementType | null>(null);

  if (productQuery.isError && isNotFound(productQuery.error)) {
    return (
      <ScreenContainer>
        <EmptyState icon={SearchX} title="Produit introuvable" description="Ce produit n'existe pas ou a été supprimé." />
      </ScreenContainer>
    );
  }

  const queries = [productQuery, stockQuery, movementsQuery];
  const failed = queries.filter((q) => q.isError);
  if (failed.length > 0) {
    return (
      <ScreenContainer>
        <ErrorState
          message={errorMessage(failed[0].error)}
          onRetry={() => failed.forEach((q) => void q.refetch())}
        />
      </ScreenContainer>
    );
  }

  const product = productQuery.data;
  const stock = stockQuery.data;
  const movements = movementsQuery.data;
  if (product === undefined || stock === undefined || movements === undefined) {
    return (
      <ScreenContainer>
        <SkeletonDetail />
      </ScreenContainer>
    );
  }

  const level = stock.find((s) => s.productId === productId);
  const quantity =
    level?.quantity ?? movements.reduce((sum, m) => sum + (m.type === "in" ? m.quantity : -m.quantity), 0);

  const openForm = (type: MovementType) => {
    createMovement.reset();
    setFormType(type);
  };

  const submitMovement = (values: MovementFormValues) => {
    if (formType === null) return;
    createMovement.mutate(
      { productId, type: formType, ...values },
      { onSuccess: () => setFormType(null) },
    );
  };

  return (
    <ScreenContainer>
      <FlatList
        data={movements}
        keyExtractor={(item) => String(item.id)}
        contentContainerClassName="gap-3 p-5 pb-10"
        ListHeaderComponent={
          <ProductHeader
            product={product}
            level={level}
            quantity={quantity}
            onMovement={openForm}
            hasMovements={movements.length > 0}
          />
        }
        ListEmptyComponent={
          <EmptyState icon={History} title="Aucun mouvement" description="Enregistrez une entrée pour commencer." />
        }
        renderItem={({ item, index }) => (
          <FadeInItem index={index}>
            <MovementRow movement={item} unit={product.unit} />
          </FadeInItem>
        )}
      />

      <Sheet
        visible={formType !== null}
        title={formType === "out" ? "Nouvelle sortie" : "Nouvelle entrée"}
        onClose={() => setFormType(null)}
        busy={createMovement.isPending}
      >
        {formType !== null ? (
          <MovementForm
            key={formType}
            type={formType}
            unit={product.unit}
            onSubmit={submitMovement}
            onCancel={() => setFormType(null)}
            submitting={createMovement.isPending}
            apiError={createMovement.isError ? movementError(createMovement.error) : null}
            onQuantityChange={() => {
              if (createMovement.isError) createMovement.reset();
            }}
          />
        ) : null}
      </Sheet>
    </ScreenContainer>
  );
}
