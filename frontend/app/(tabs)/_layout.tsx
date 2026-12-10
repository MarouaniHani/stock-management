import { Tabs } from "expo-router";
import { Bell, Boxes, Package, Sparkles } from "lucide-react-native";

import { useAlerts } from "../../src/api/stock";
import { useThemeColors } from "../../src/theme/colors";

export default function TabsLayout() {
  const colors = useThemeColors();
  const alerts = useAlerts();
  const alertCount = alerts.data?.length ?? 0;

  return (
    <Tabs
      screenOptions={{
        headerShadowVisible: false,
        headerTitleStyle: { fontFamily: "Inter_700Bold" },
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.muted,
        tabBarLabelStyle: { fontFamily: "Inter_600SemiBold" },
        tabBarStyle: { borderTopWidth: 0, elevation: 0 },
      }}
    >
      <Tabs.Screen
        name="index"
        options={{
          title: "Stock",
          tabBarIcon: ({ color, size }) => <Boxes color={color} size={size} />,
        }}
      />
      <Tabs.Screen
        name="alerts"
        options={{
          title: "Alertes",
          tabBarIcon: ({ color, size }) => <Bell color={color} size={size} />,
          tabBarBadge: alertCount > 0 ? alertCount : undefined,
          tabBarBadgeStyle: { backgroundColor: colors.alert, color: colors.inverse, fontFamily: "Inter_600SemiBold" },
        }}
      />
      <Tabs.Screen
        name="products"
        options={{
          title: "Produits",
          tabBarIcon: ({ color, size }) => <Package color={color} size={size} />,
        }}
      />
      <Tabs.Screen
        name="assistant"
        options={{
          title: "Assistant",
          tabBarIcon: ({ color, size }) => <Sparkles color={color} size={size} />,
        }}
      />
    </Tabs>
  );
}
