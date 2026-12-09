/**
 * Mocks globaux de bibliothèques natives (setupFiles, avant chaque fichier de test).
 */

// Sans mesure native, SafeAreaProvider ne rend rien : le mock officiel fournit des insets fixes.
jest.mock("react-native-safe-area-context", () => require("react-native-safe-area-context/jest/mock").default);
