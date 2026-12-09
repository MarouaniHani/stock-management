/**
 * Test de fumée de la navigation réelle (Expo Router), à partir des fichiers de frontend/app/.
 * Placé hors de app/ pour qu'Expo Router ne le prenne pas pour une route.
 */
import path from "path";

import { renderRouter, screen, testRouter } from "expo-router/testing-library";

const APP_DIR = path.resolve(__dirname, "..", "app");

it(
  "affiche les onglets Stock, Alertes, Produits et ouvre la fiche /products/1",
  async () => {
    await renderRouter(APP_DIR, { initialUrl: "/" });

    expect((await screen.findAllByText("Stock")).length).toBeGreaterThanOrEqual(1);
    expect(screen.getAllByText("Alertes").length).toBeGreaterThanOrEqual(1);
    expect(screen.getAllByText("Produits").length).toBeGreaterThanOrEqual(1);

    await testRouter.push("/products/1");

    expect(await screen.findByText("CAB-001", {}, { timeout: 10000 })).toBeOnTheScreen();
    expect(screen.getAllByText("Câble RJ45").length).toBeGreaterThanOrEqual(1);
  },
  120000,
);

it.each(["abc", "99999999999999999999"])(
  "affiche « Produit introuvable » pour un id de route non valide (/products/%s)",
  async (id) => {
    await renderRouter(APP_DIR, { initialUrl: `/products/${id}` });

    expect(await screen.findByText("Produit introuvable", {}, { timeout: 10000 })).toBeOnTheScreen();
  },
  120000,
);
