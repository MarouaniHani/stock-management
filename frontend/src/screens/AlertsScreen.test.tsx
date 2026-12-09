import { fireEvent, screen, within } from "@testing-library/react-native";

import { mockRouter } from "../mocks/expoRouter";
import { failOnce, holdGet, renderWithClient, respondWith } from "../test-utils";
import AlertsScreen from "./AlertsScreen";

jest.mock("expo-router", () => require("../mocks/expoRouter").expoRouterMock);

describe("AlertsScreen (GET /stock/alerts)", () => {
  it("affiche des squelettes (conteneur « Chargement ») pendant le chargement", async () => {
    const gate = holdGet("/stock/alerts");
    await renderWithClient(<AlertsScreen />);

    expect(screen.getByLabelText("Chargement")).toBeOnTheScreen();

    gate.release();
    expect(await screen.findByText("Vis inox")).toBeOnTheScreen();
    expect(screen.queryByLabelText("Chargement")).not.toBeOnTheScreen();
  });

  it("n'affiche que les produits sous le seuil, avec badge, quantité et seuil", async () => {
    await renderWithClient(<AlertsScreen />);

    const list = await screen.findByTestId("alerts-list");

    const vis = await within(list).findByRole("button", { name: "Ouvrir Vis inox" });
    expect(within(vis).getByText("VIS-002")).toBeOnTheScreen();
    expect(within(vis).getByText("Sous le seuil")).toBeOnTheScreen();
    expect(within(vis).getByText("3")).toBeOnTheScreen();
    expect(within(vis).getByText("Seuil : 10")).toBeOnTheScreen();

    const ruban = within(list).getByRole("button", { name: "Ouvrir Ruban adhésif" });
    expect(within(ruban).getByText("Sous le seuil")).toBeOnTheScreen();
    expect(within(ruban).getByText("2")).toBeOnTheScreen();
    expect(within(ruban).getByText("Seuil : 2")).toBeOnTheScreen();

    // Au-dessus du seuil (CAB-001) ou sans seuil (GAN-003) : absents.
    expect(screen.queryByText("Câble RJ45")).not.toBeOnTheScreen();
    expect(screen.queryByText("CAB-001")).not.toBeOnTheScreen();
    expect(screen.queryByText("Gants de protection")).not.toBeOnTheScreen();
  });

  it("ouvre la fiche produit au toucher d'une alerte", async () => {
    await renderWithClient(<AlertsScreen />);

    await fireEvent.press(await screen.findByRole("button", { name: "Ouvrir Ruban adhésif" }));

    expect(mockRouter.push).toHaveBeenCalledWith("/products/4");
  });

  it("affiche « Aucune alerte » quand aucun produit n'est sous le seuil", async () => {
    respondWith("/stock/alerts", []);
    await renderWithClient(<AlertsScreen />);

    expect(await screen.findByText("Aucune alerte")).toBeOnTheScreen();
  });

  it("affiche une erreur et relance la requête avec « Réessayer »", async () => {
    failOnce("get", "/stock/alerts");
    await renderWithClient(<AlertsScreen />);

    expect(await screen.findByText("Impossible de charger les données")).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole("button", { name: "Réessayer" }));

    expect(await screen.findByText("Vis inox")).toBeOnTheScreen();
    expect(screen.queryByText("Impossible de charger les données")).not.toBeOnTheScreen();
  });
});
