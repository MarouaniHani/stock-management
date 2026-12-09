import { act, fireEvent, screen, within } from "@testing-library/react-native";

import { addProduct } from "../mocks/data";
import { mockRouter } from "../mocks/expoRouter";
import { failOnce, holdGet, networkErrorOnce, renderWithClient, respondWith } from "../test-utils";
import StockScreen from "./StockScreen";

jest.mock("expo-router", () => require("../mocks/expoRouter").expoRouterMock);

describe("StockScreen (GET /stock)", () => {
  it("affiche des squelettes (conteneur « Chargement ») pendant le chargement", async () => {
    const gate = holdGet("/stock");
    await renderWithClient(<StockScreen />);

    expect(screen.getByLabelText("Chargement")).toBeOnTheScreen();

    gate.release();
    expect(await screen.findByText("Câble RJ45")).toBeOnTheScreen();
    expect(screen.queryByLabelText("Chargement")).not.toBeOnTheScreen();
  });

  it("affiche SKU, nom, quantité et unité de chaque produit", async () => {
    await renderWithClient(<StockScreen />);

    const cable = await screen.findByRole("button", { name: "Ouvrir Câble RJ45" });
    expect(within(cable).getByText("CAB-001")).toBeOnTheScreen();
    expect(within(cable).getByText("Câble RJ45")).toBeOnTheScreen();
    expect(within(cable).getByText("12")).toBeOnTheScreen();
    expect(within(cable).getByText("pièce")).toBeOnTheScreen();

    const vis = screen.getByRole("button", { name: "Ouvrir Vis inox" });
    expect(within(vis).getByText("VIS-002")).toBeOnTheScreen();
    expect(within(vis).getByText("3")).toBeOnTheScreen();
    expect(within(vis).getByText("boîte")).toBeOnTheScreen();

    const gants = screen.getByRole("button", { name: "Ouvrir Gants de protection" });
    expect(within(gants).getByText("GAN-003")).toBeOnTheScreen();
    expect(within(gants).getByText("0")).toBeOnTheScreen();
    expect(within(gants).getByText("paire")).toBeOnTheScreen();

    expect(screen.getByRole("button", { name: "Ouvrir Ruban adhésif" })).toBeOnTheScreen();
  });

  it("affiche le badge « Sous le seuil » uniquement pour les produits sous le seuil", async () => {
    await renderWithClient(<StockScreen />);

    const vis = await screen.findByRole("button", { name: "Ouvrir Vis inox" });
    expect(within(vis).getByText("Sous le seuil")).toBeOnTheScreen();
    const ruban = screen.getByRole("button", { name: "Ouvrir Ruban adhésif" });
    expect(within(ruban).getByText("Sous le seuil")).toBeOnTheScreen();

    const cable = screen.getByRole("button", { name: "Ouvrir Câble RJ45" });
    expect(within(cable).queryByText("Sous le seuil")).not.toBeOnTheScreen();
    // Seuil à 0 = pas d'alerte, même avec une quantité nulle.
    const gants = screen.getByRole("button", { name: "Ouvrir Gants de protection" });
    expect(within(gants).queryByText("Sous le seuil")).not.toBeOnTheScreen();

    expect(screen.getAllByText("Sous le seuil")).toHaveLength(2);
  });

  it("ouvre la fiche produit au toucher d'une ligne", async () => {
    await renderWithClient(<StockScreen />);

    await fireEvent.press(await screen.findByRole("button", { name: "Ouvrir Vis inox" }));

    expect(mockRouter.push).toHaveBeenCalledWith("/products/2");
  });

  it("recharge le stock en tirant la liste (pull-to-refresh)", async () => {
    await renderWithClient(<StockScreen />);
    await screen.findByText("Câble RJ45");
    expect(screen.queryByText("Nouveau carton")).not.toBeOnTheScreen();

    addProduct({ sku: "NEW-005", name: "Nouveau carton", unit: "carton", minThreshold: 0 });
    const list = screen.getByTestId("stock-list");
    await act(async () => {
      list.props.refreshControl.props.onRefresh();
    });

    expect(await screen.findByText("Nouveau carton")).toBeOnTheScreen();
  });

  it("affiche « Aucun produit en stock » quand la liste est vide", async () => {
    respondWith("/stock", []);
    await renderWithClient(<StockScreen />);

    expect(await screen.findByText("Aucun produit en stock")).toBeOnTheScreen();
  });

  it("affiche une erreur et relance la requête avec « Réessayer »", async () => {
    failOnce("get", "/stock");
    await renderWithClient(<StockScreen />);

    expect(await screen.findByText("Impossible de charger les données")).toBeOnTheScreen();
    expect(screen.queryByText("Câble RJ45")).not.toBeOnTheScreen();

    await fireEvent.press(screen.getByRole("button", { name: "Réessayer" }));

    expect(await screen.findByText("Câble RJ45")).toBeOnTheScreen();
    expect(screen.queryByText("Impossible de charger les données")).not.toBeOnTheScreen();
  });

  it("affiche un message en français quand l'API est injoignable (erreur réseau)", async () => {
    networkErrorOnce("get", "/stock");
    await renderWithClient(<StockScreen />);

    expect(await screen.findByText("Impossible de charger les données")).toBeOnTheScreen();
    expect(screen.getByText(/serveur est injoignable/)).toBeOnTheScreen();
    expect(screen.queryByText(/fetch/i)).not.toBeOnTheScreen();

    await fireEvent.press(screen.getByRole("button", { name: "Réessayer" }));
    expect(await screen.findByText("Câble RJ45")).toBeOnTheScreen();
  });
});
