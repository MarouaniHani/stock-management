import { useRouter } from "expo-router";
import { PackagePlus, Pencil, Plus, Trash2 } from "lucide-react-native";
import { useState } from "react";
import { FlatList, RefreshControl, Text, View } from "react-native";

import { errorMessage } from "../api/errors";
import { useCreateProduct, useDeleteProduct, useProducts, useUpdateProduct } from "../api/products";
import type { Product } from "../api/types";
import {
  AnimatedPressable,
  Badge,
  Button,
  cardClassName,
  ConfirmDialog,
  EmptyState,
  ErrorState,
  FadeInItem,
  IconButton,
  ListHeader,
  ProductForm,
  type ProductFormValues,
  ScreenContainer,
  Sheet,
  SkeletonList,
} from "../components";
import { usePullToRefresh } from "../hooks/usePullToRefresh";
import { useThemeColors } from "../theme/colors";

type FormState = { mode: "create" } | { mode: "edit"; product: Product } | null;

interface ProductRowProps {
  product: Product;
  onOpen: () => void;
  onEdit: () => void;
  onDelete: () => void;
}

function ProductRow({ product, onOpen, onEdit, onDelete }: ProductRowProps) {
  return (
    <View className={`${cardClassName} flex-row items-center gap-3`}>
      <AnimatedPressable
        accessibilityRole="button"
        accessibilityLabel={`Ouvrir ${product.name}`}
        onPress={onOpen}
        pressedScale={0.98}
        className="flex-1"
        contentClassName="gap-1.5"
      >
        <Text className="font-inter-medium text-xs uppercase tracking-wider text-content-muted dark:text-content-muted-dark">
          {product.sku}
        </Text>
        <Text className="font-inter-bold text-lg text-content dark:text-content-dark">{product.name}</Text>
        <View className="mt-1 flex-row flex-wrap items-center gap-2">
          <Badge label={product.unit} tone="primary" />
          {product.minThreshold > 0 ? (
            <Text className="font-inter text-sm text-content-muted dark:text-content-muted-dark">
              {`Seuil : ${product.minThreshold}`}
            </Text>
          ) : null}
        </View>
      </AnimatedPressable>
      <IconButton icon={Pencil} label={`Modifier ${product.sku}`} onPress={onEdit} tone="primary" />
      <IconButton icon={Trash2} label={`Supprimer ${product.sku}`} onPress={onDelete} tone="danger" />
    </View>
  );
}

/** Onglet Produits : catalogue, création, modification et suppression. */
export default function ProductsScreen() {
  const router = useRouter();
  const colors = useThemeColors();
  const { data, isPending, isError, error, refetch } = useProducts();
  const { refreshing, onRefresh } = usePullToRefresh(refetch);

  const createProduct = useCreateProduct();
  const updateProduct = useUpdateProduct();
  const deleteProduct = useDeleteProduct();

  const [form, setForm] = useState<FormState>(null);
  const [toDelete, setToDelete] = useState<Product | null>(null);

  const openForm = (next: Exclude<FormState, null>) => {
    createProduct.reset();
    updateProduct.reset();
    setForm(next);
  };

  const submitForm = (values: ProductFormValues) => {
    if (form === null) return;
    const close = () => setForm(null);
    if (form.mode === "create") {
      createProduct.mutate(values, { onSuccess: close });
    } else {
      const { name, unit, minThreshold } = values;
      updateProduct.mutate({ id: form.product.id, name, unit, minThreshold }, { onSuccess: close });
    }
  };

  const askDelete = (product: Product) => {
    deleteProduct.reset();
    setToDelete(product);
  };

  const confirmDelete = () => {
    if (toDelete === null) return;
    deleteProduct.mutate(toDelete.id, { onSuccess: () => setToDelete(null) });
  };

  if (isPending) {
    return (
      <ScreenContainer>
        <SkeletonList count={5} />
      </ScreenContainer>
    );
  }

  if (isError) {
    return (
      <ScreenContainer>
        <ErrorState message={errorMessage(error)} onRetry={() => void refetch()} />
      </ScreenContainer>
    );
  }

  const formMutation = form?.mode === "edit" ? updateProduct : createProduct;

  return (
    <ScreenContainer>
      <FlatList
        data={data}
        keyExtractor={(item) => String(item.id)}
        contentContainerClassName="gap-4 p-5 pb-10"
        ListHeaderComponent={
          <ListHeader
            title="Catalogue"
            subtitle={`${data.length} produit${data.length > 1 ? "s" : ""}`}
            action={
              <Button label="Nouveau produit" icon={Plus} size="lg" onPress={() => openForm({ mode: "create" })} />
            }
          />
        }
        ListEmptyComponent={
          <EmptyState
            icon={PackagePlus}
            title="Aucun produit"
            description="Ajoutez votre premier produit avec « Nouveau produit »."
          />
        }
        renderItem={({ item, index }) => (
          <FadeInItem index={index}>
            <ProductRow
              product={item}
              onOpen={() => router.push(`/products/${item.id}`)}
              onEdit={() => openForm({ mode: "edit", product: item })}
              onDelete={() => askDelete(item)}
            />
          </FadeInItem>
        )}
        refreshControl={
          <RefreshControl
            refreshing={refreshing}
            onRefresh={onRefresh}
            tintColor={colors.primary}
            colors={[colors.primary]}
          />
        }
      />

      <Sheet
        visible={form !== null}
        title={form?.mode === "edit" ? "Modifier le produit" : "Nouveau produit"}
        onClose={() => setForm(null)}
        busy={formMutation.isPending}
      >
        {form !== null ? (
          <ProductForm
            key={form.mode === "edit" ? form.product.id : "new"}
            product={form.mode === "edit" ? form.product : undefined}
            onSubmit={submitForm}
            onCancel={() => setForm(null)}
            submitting={formMutation.isPending}
            apiError={formMutation.isError ? errorMessage(formMutation.error) : null}
          />
        ) : null}
      </Sheet>

      <ConfirmDialog
        visible={toDelete !== null}
        title={toDelete ? `Supprimer le produit ${toDelete.sku} ?` : ""}
        message="Cette action est définitive. Un produit qui a des mouvements de stock ne peut pas être supprimé."
        onConfirm={confirmDelete}
        onCancel={() => setToDelete(null)}
        loading={deleteProduct.isPending}
        error={
          deleteProduct.isError ? { title: "Suppression impossible", message: errorMessage(deleteProduct.error) } : null
        }
      />
    </ScreenContainer>
  );
}
