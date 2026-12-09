// Point d'entrée de l'application.
//
// global.css est importé AVANT expo-router : sur le web en développement, Metro injecte
// le CSS via un <style> au moment où ce module s'exécute. Le runtime web de
// react-native-css-interop lit la variable --css-interop-darkMode à son chargement ;
// s'il ne la trouve pas encore, il installe un MutationObserver qui appelle
// colorScheme.set() dès l'arrivée du style, ce qui lève « Cannot manually set color
// scheme, as dark mode is type 'media' ». En chargeant le CSS d'abord, le runtime voit
// directement darkMode "media" et suit le schéma du système (prefers-color-scheme).
//
// L'ORDRE DE CES DEUX IMPORTS EST OBLIGATOIRE : ne pas les inverser, et ne pas
// réimporter global.css ailleurs (ex. app/_layout.tsx). L'erreur vient d'un défaut de
// react-native-css-interop 0.2.7 (set("system") lève même en mode "media") ; après une
// mise à jour de NativeWind, vérifier si ce défaut est corrigé en amont.
import "./global.css";
import "expo-router/entry";
