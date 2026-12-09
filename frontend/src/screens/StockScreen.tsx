import { useRouter } from "expo-router";
import { PackageOpen } from "lucide-react-native";
import { FlatList, RefreshControl } from "react-native";

import { errorMessage } from "../api/errors";
import { useStock } from "../api/stock";
import { EmptyState, ErrorState, FadeInItem, ListHeader, ScreenContainer, SkeletonList, StockRow } from "../components";
import { usePullToRefresh } from "../hooks/usePullToRefresh";
import { useThemeColors } from "../theme/colors";

function summary(total: number, below: number): string {
  const products = `${total} produit${total > 1 ? "s" : ""}`;
  return below > 0 ? `${products} · ${below} sous le seuil` : products;
}

/** Onglet Stock : quantité actuelle de chaque produit (GET /stock). */
export default function StockScreen() {
  const router = useRouter();
  const colors = useThemeColors();
  const { data, isPending, isError, error, refetch } = useStock();
  const { refreshing, onRefresh } = usePullToRefresh(refetch);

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

  const below = data.filter((s) => s.belowThreshold).length;

  return (
    <ScreenContainer>
      <FlatList
        testID="stock-list"
        data={data}
        keyExtractor={(item) => String(item.productId)}
        contentContainerClassName="gap-4 p-5 pb-10"
        ListHeaderComponent={
          data.length > 0 ? <ListHeader title="Stock actuel" subtitle={summary(data.length, below)} /> : undefined
        }
        ListEmptyComponent={
          <EmptyState
            icon={PackageOpen}
            title="Aucun produit en stock"
            description="Créez un produit dans l'onglet Produits pour commencer."
          />
        }
        renderItem={({ item, index }) => (
          <FadeInItem index={index}>
            <StockRow item={item} onPress={() => router.push(`/products/${item.productId}`)} />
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
    </ScreenContainer>
  );
}
