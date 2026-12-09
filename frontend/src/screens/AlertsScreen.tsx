import { useRouter } from "expo-router";
import { BellOff } from "lucide-react-native";
import { FlatList, RefreshControl } from "react-native";

import { errorMessage } from "../api/errors";
import { useAlerts } from "../api/stock";
import { EmptyState, ErrorState, FadeInItem, ListHeader, ScreenContainer, SkeletonList, StockRow } from "../components";
import { usePullToRefresh } from "../hooks/usePullToRefresh";
import { useThemeColors } from "../theme/colors";

/** Onglet Alertes : produits sous leur seuil (GET /stock/alerts). */
export default function AlertsScreen() {
  const router = useRouter();
  const colors = useThemeColors();
  const { data, isPending, isError, error, refetch } = useAlerts();
  const { refreshing, onRefresh } = usePullToRefresh(refetch);

  if (isPending) {
    return (
      <ScreenContainer>
        <SkeletonList count={3} />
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

  return (
    <ScreenContainer>
      <FlatList
        testID="alerts-list"
        data={data}
        keyExtractor={(item) => String(item.productId)}
        contentContainerClassName="gap-4 p-5 pb-10"
        ListHeaderComponent={
          data.length > 0 ? (
            <ListHeader
              title="À réapprovisionner"
              subtitle={`${data.length} produit${data.length > 1 ? "s" : ""} au niveau ou sous le seuil d'alerte`}
            />
          ) : undefined
        }
        ListEmptyComponent={
          <EmptyState icon={BellOff} title="Aucune alerte" description="Tous les produits sont au-dessus de leur seuil." />
        }
        renderItem={({ item, index }) => (
          <FadeInItem index={index}>
            <StockRow item={item} showThreshold onPress={() => router.push(`/products/${item.productId}`)} />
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
