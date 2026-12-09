/**
 * Faux module `expo-router` pour les tests d'écrans (src/screens/*).
 * Usage dans un fichier de test :
 *   jest.mock("expo-router", () => require("../mocks/expoRouter").expoRouterMock);
 *   import { mockRouter } from "../mocks/expoRouter";
 *   expect(mockRouter.push).toHaveBeenCalledWith("/products/2");
 */
import { cloneElement, createElement, isValidElement, type ReactElement, type ReactNode } from "react";
import { Text } from "react-native";

export const mockRouter = {
  push: jest.fn(),
  back: jest.fn(),
  replace: jest.fn(),
  navigate: jest.fn(),
  canGoBack: jest.fn(() => true),
  setParams: jest.fn(),
  dismiss: jest.fn(),
};

interface LinkProps {
  href: unknown;
  asChild?: boolean;
  children?: ReactNode;
  [key: string]: unknown;
}

function Link({ href, asChild, children, ...rest }: LinkProps) {
  const onPress = () => mockRouter.push(href);
  if (asChild && isValidElement(children)) {
    return cloneElement(children as ReactElement<{ onPress?: () => void }>, { onPress });
  }
  return createElement(Text, { ...rest, onPress, accessibilityRole: "link" }, children);
}

const Screen = () => null;
const Stack = Object.assign(() => null, { Screen });
const Tabs = Object.assign(() => null, { Screen });

export const expoRouterMock = {
  __esModule: true,
  useRouter: () => mockRouter,
  router: mockRouter,
  Link,
  Redirect: () => null,
  Stack,
  Tabs,
  useLocalSearchParams: jest.fn(() => ({})),
  useGlobalSearchParams: jest.fn(() => ({})),
  useSegments: jest.fn(() => []),
  usePathname: jest.fn(() => "/"),
  useNavigation: jest.fn(() => ({ setOptions: jest.fn(), addListener: jest.fn(() => jest.fn()) })),
  useFocusEffect: jest.fn(),
};
