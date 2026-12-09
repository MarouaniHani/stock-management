import { useLocalSearchParams } from "expo-router";

import ProductDetailScreen from "../../src/screens/ProductDetailScreen";

export default function ProductDetailRoute() {
  const { id } = useLocalSearchParams<{ id: string }>();
  // Id non numérique ou hors des entiers sûrs : -1, l'API répond 404 et l'écran affiche « Produit introuvable ».
  const parsed = /^\d+$/.test(id ?? "") ? Number(id) : NaN;
  const productId = Number.isSafeInteger(parsed) ? parsed : -1;
  return <ProductDetailScreen productId={productId} />;
}
